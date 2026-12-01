package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/attendance"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/employees"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/identity"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/leave"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/organization"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/payroll"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/modules/settings"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/platform/config"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/platform/migrate"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/platform/postgres"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/platform/web"
	"github.com/fajarfauzian/employe_management_frontend/backend/internal/platform/workday"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type counts struct {
	employees, attendance, leaves, corrections, components, salaries int
}

func main() {
	months := flag.Int("months", 3, "Months of attendance and payroll to create, counting the current month")
	dryRun := flag.Bool("dry-run", false, "Run everything inside a transaction and roll it back")
	flag.Parse()
	if err := run(*months, *dryRun); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var errDryRun = errors.New("dry run")

func run(months int, dryRun bool) error {
	if months < 1 || months > 6 {
		return errors.New("months must be between 1 and 6")
	}
	if err := config.LoadDotEnv(); err != nil {
		return err
	}
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		return errors.New("SEED_PASSWORD is required")
	}
	hash, err := identity.HashPassword(password)
	if err != nil {
		return err
	}
	db, pool, err := postgres.Open(os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	readiness, err := migrate.Readiness(pool)
	if err != nil {
		return errors.New("could not load Goose migration versions")
	}
	if err := readiness(ctx); err != nil {
		return errors.New("database is unavailable or required migrations are pending")
	}
	db = db.WithContext(ctx)
	now := time.Now()
	today := workday.Date(now)
	first := time.Date(today.Year(), today.Month()-time.Month(months-1), 1, 0, 0, 0, 0, time.UTC)
	var total counts
	err = db.Transaction(func(tx *gorm.DB) error {
		actor, err := administrator(tx)
		if err != nil {
			return err
		}
		if total, err = seed(tx, hash, now, today, first); err != nil {
			return err
		}
		for period := first; !period.After(today); period = period.AddDate(0, 1, 0) {
			month, year := int(period.Month()), period.Year()
			processed, _, err := payroll.Generate(tx, actor, month, year)
			if err != nil {
				return fmt.Errorf("could not calculate payroll for %d-%02d: %w", year, month, err)
			}
			total.salaries += processed
			if year == today.Year() && period.Month() == today.Month() {
				continue
			}
			paidAt := time.Date(year, period.Month(), 25, 3, 0, 0, 0, time.UTC)
			if err := tx.Model(&payroll.Salary{}).Where(`"periodMonth" = ? AND "periodYear" = ? AND NOT "isPaid"`, month, year).
				Updates(map[string]any{"isPaid": true, "paidAt": paidAt, "updatedAt": time.Now().UTC()}).Error; err != nil {
				return err
			}
		}
		if dryRun {
			return errDryRun
		}
		return nil
	})
	if err != nil && !errors.Is(err, errDryRun) {
		return err
	}
	if dryRun {
		fmt.Println("Dry run finished. Nothing was saved.")
	}
	fmt.Printf("Seed finished: %d employees, %d attendance records, %d leave requests, %d attendance corrections, %d payroll components, %d salary slips.\n",
		total.employees, total.attendance, total.leaves, total.corrections, total.components, total.salaries)
	fmt.Println("Every seeded account logs in with SEED_PASSWORD:")
	for _, p := range people {
		state := p.role
		if p.status == "RESIGNED" {
			state += ", resigned and cannot log in"
		}
		fmt.Printf("  %-26s %-20s %s\n", p.email, p.name, state)
	}
	return nil
}

func administrator(tx *gorm.DB) (identity.Actor, error) {
	var row struct {
		UserID     string
		Email      string
		EmployeeID *string
		Name       *string
	}
	err := tx.Raw(`SELECT u.id AS user_id, u.email, e.id AS employee_id, e.name FROM "User" u
		JOIN "Role" r ON r.id = u."roleId" LEFT JOIN "Employee" e ON e."userId" = u.id
		WHERE r.name = 'SUPER_ADMIN' ORDER BY u."createdAt" LIMIT 1`).Scan(&row).Error
	if err != nil {
		return identity.Actor{}, err
	}
	if row.UserID == "" {
		return identity.Actor{}, errors.New("create the first administrator with cmd/bootstrap before seeding")
	}
	var others int64
	if err := tx.Model(&employees.Employee{}).Where(`"userId" IS DISTINCT FROM ?`, row.UserID).Count(&others).Error; err != nil {
		return identity.Actor{}, err
	}
	if others > 0 {
		return identity.Actor{}, errors.New("seed only runs on a database that has nothing but the first administrator, reset the database first")
	}
	return identity.Actor{ID: row.UserID, Email: row.Email, Name: row.Name, Role: "SUPER_ADMIN", EmployeeID: row.EmployeeID}, nil
}

func seed(tx *gorm.DB, hash string, now, today, first time.Time) (counts, error) {
	var total counts
	random := rand.New(rand.NewPCG(2026, 12))
	cfg, err := company(tx)
	if err != nil {
		return total, err
	}
	for _, item := range holidays {
		date, _ := time.Parse(time.DateOnly, item.date)
		var found int64
		if err := tx.Model(&settings.Holiday{}).Where("date = ?", date).Count(&found).Error; err != nil {
			return total, err
		}
		if found == 0 {
			if err := tx.Create(&settings.Holiday{ID: uuid.NewString(), Date: date, Name: item.name}).Error; err != nil {
				return total, err
			}
		}
	}
	off, err := settings.HolidayDates(tx, first.AddDate(0, -1, 0), today.AddDate(0, 2, 0))
	if err != nil {
		return total, err
	}
	departmentIDs := map[string]string{}
	for _, item := range departments {
		var row organization.Department
		err := tx.Where("lower(name) = lower(?)", item.name).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			row = organization.Department{ID: uuid.NewString(), Name: item.name, Description: web.Ptr(item.description)}
			err = tx.Create(&row).Error
		}
		if err != nil {
			return total, err
		}
		departmentIDs[item.name] = row.ID
	}
	positionIDs := map[string]string{}
	for _, item := range positions {
		var row organization.Position
		err := tx.Where("lower(name) = lower(?)", item.name).Take(&row).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			row = organization.Position{ID: uuid.NewString(), Name: item.name, SalaryBase: item.salary}
			err = tx.Create(&row).Error
		}
		if err != nil {
			return total, err
		}
		positionIDs[item.name] = row.ID
	}
	roleIDs := map[string]string{}
	var roles []identity.Role
	if err := tx.Find(&roles).Error; err != nil {
		return total, err
	}
	for _, role := range roles {
		roleIDs[role.Name] = role.ID
	}
	ids := map[string]string{}
	joins := map[string]time.Time{}
	for index, p := range people {
		roleID, ok := roleIDs[p.role]
		if !ok {
			return total, fmt.Errorf("role %s is missing, run cmd/bootstrap first", p.role)
		}
		born, _ := time.Parse(time.DateOnly, p.born)
		joined := today.AddDate(0, 0, -p.joinedDaysAgo)
		if p.joined != "" {
			joined, _ = time.Parse(time.DateOnly, p.joined)
		}
		user := identity.User{ID: uuid.NewString(), Email: p.email, RoleID: roleID, Password: hash}
		if err := tx.Create(&user).Error; err != nil {
			return total, err
		}
		employee := profile(p, index+1, born, joined, cfg)
		employee.ID, employee.UserID = uuid.NewString(), &user.ID
		employee.DepartmentID = web.Ptr(departmentIDs[p.department])
		employee.PositionID = web.Ptr(positionIDs[p.position])
		if p.manager != "" {
			employee.ManagerID = web.Ptr(ids[p.manager])
		}
		employee.OnboardedAt = web.Ptr(now.UTC())
		if err := tx.Create(&employee).Error; err != nil {
			return total, err
		}
		ids[p.key], joins[p.key] = employee.ID, joined
		total.employees++
	}
	components := []payroll.PayrollComponent{
		{EmployeeID: ids["andi"], Name: "Tunjangan jabatan", Type: "ALLOWANCE", Amount: 2000000},
		{EmployeeID: ids["sari"], Name: "Tunjangan jabatan", Type: "ALLOWANCE", Amount: 1500000},
		{EmployeeID: ids["dewi"], Name: "Tunjangan jabatan", Type: "ALLOWANCE", Amount: 1500000},
		{EmployeeID: ids["bayu"], Name: "Tunjangan jabatan", Type: "ALLOWANCE", Amount: 1500000},
		{EmployeeID: ids["rina"], Name: "Tunjangan jabatan", Type: "ALLOWANCE", Amount: 1500000},
		{EmployeeID: ids["agus"], Name: "Potongan koperasi", Type: "DEDUCTION", Amount: 150000},
	}
	for _, key := range []string{"rizky", "agus", "putri", "hendra", "nadia", "siti", "dimas", "yudi", "melati"} {
		components = append(components, payroll.PayrollComponent{EmployeeID: ids[key], Name: "Tunjangan transport", Type: "ALLOWANCE", Amount: 500000})
	}
	for index := range components {
		components[index].ID = uuid.NewString()
	}
	if err := tx.Create(&components).Error; err != nil {
		return total, err
	}
	total.components = len(components)
	previous := time.Date(today.Year(), today.Month()-1, 1, 0, 0, 0, 0, time.UTC)
	away := map[string]map[time.Time]bool{}
	request := func(key, kind, status string, start time.Time, days int, reason string, decided map[string]string) error {
		start = nextWorking(start, off)
		end := start
		for added := 1; added < days; added++ {
			end = nextWorking(end.AddDate(0, 0, 1), off)
		}
		row := leave.LeaveRequest{ID: uuid.NewString(), EmployeeID: ids[key], Type: kind, StartDate: start, EndDate: end,
			Duration: int32(workday.Count(start, end, off)), Reason: reason, Status: status}
		stamp := web.Ptr(start.AddDate(0, 0, -3).Add(3 * time.Hour))
		if manager, ok := decided["manager"]; ok {
			row.ManagerApproverID, row.ManagerApprovedAt = web.Ptr(ids[manager]), stamp
		}
		if hr, ok := decided["hr"]; ok {
			row.HRApproverID, row.HRApprovedAt = web.Ptr(ids[hr]), stamp
		}
		if rejecter, ok := decided["rejected"]; ok {
			row.RejectedByID, row.RejectedAt = web.Ptr(ids[rejecter]), stamp
			row.RejectionReason = web.Ptr(decided["reason"])
		}
		if status == "HR_APPROVED" {
			if away[key] == nil {
				away[key] = map[time.Time]bool{}
			}
			for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
				away[key][day] = true
			}
		}
		total.leaves++
		return tx.Create(&row).Error
	}
	leaves := []func() error{
		func() error {
			return request("putri", "ANNUAL", "HR_APPROVED", previous.AddDate(0, 0, 9), 3, "Liburan keluarga ke Bali", map[string]string{"manager": "andi", "hr": "sari"})
		},
		func() error {
			return request("siti", "SICK", "HR_APPROVED", previous.AddDate(0, 0, 19), 1, "Demam dan sudah periksa ke dokter", map[string]string{"manager": "bayu", "hr": "sari"})
		},
		func() error {
			return request("agus", "ANNUAL", "PENDING", today.AddDate(0, 0, 7), 2, "Menghadiri pernikahan saudara di Bogor", nil)
		},
		func() error {
			return request("hendra", "ANNUAL", "MANAGER_APPROVED", today.AddDate(0, 0, 14), 3, "Pulang kampung ke Surabaya", map[string]string{"manager": "andi"})
		},
		func() error {
			return request("yudi", "EMERGENCY", "REJECTED", today.AddDate(0, 0, 3), 1, "Mengurus dokumen kendaraan",
				map[string]string{"rejected": "rina", "reason": "Bertepatan dengan peluncuran kampanye, mohon ajukan di tanggal lain"})
		},
		func() error {
			return request("rizky", "ANNUAL", "PENDING", today.AddDate(0, 0, 10), 1, "Keperluan keluarga", nil)
		},
	}
	for _, create := range leaves {
		if err := create(); err != nil {
			return total, err
		}
	}
	recent := lastWorking(today, off, 2)
	missed := lastWorking(today, off, 4)
	disputed := lastWorking(today, off, 8)
	start, end := minutes(cfg.WorkStartTime), minutes(cfg.WorkEndTime)
	tolerance := int(cfg.LateToleranceMinutes)
	clock := func(day time.Time, value int) *time.Time {
		instant, _ := workday.TimeOn(day, fmt.Sprintf("%02d:%02d", value/60, value%60))
		return instant
	}
	jakarta := now.In(web.Jakarta)
	var rows []attendance.Attendance
	for _, p := range people {
		if p.status == "RESIGNED" {
			continue
		}
		from := first
		if joined := joins[p.key]; joined.After(from) {
			from = joined
		}
		for day := from; !day.After(today); day = day.AddDate(0, 0, 1) {
			if !workday.Working(day, off) || away[p.key][day] || (p.key == "siti" && day.Equal(missed)) {
				continue
			}
			if day.Equal(today) {
				if jakarta.Hour() < 9 || random.IntN(100) < 15 {
					continue
				}
			} else if random.IntN(100) < 3 {
				continue
			}
			arrive := start - 25 + random.IntN(tolerance+25)
			if random.IntN(100) < 10 || (p.key == "yudi" && day.Equal(disputed)) {
				arrive = start + tolerance + 1 + random.IntN(40)
			}
			if day.Equal(today) && arrive > jakarta.Hour()*60+jakarta.Minute() {
				continue
			}
			record := attendance.Attendance{ID: uuid.NewString(), EmployeeID: ids[p.key], Date: day, CheckIn: clock(day, arrive)}
			if !day.Equal(today) && !(p.key == "putri" && day.Equal(recent)) {
				leaveAt := end + random.IntN(25)
				switch roll := random.IntN(100); {
				case roll < 12:
					leaveAt = end + 45 + random.IntN(120)
				case roll < 16:
					leaveAt = end - 75 + random.IntN(60)
				}
				record.CheckOut = clock(day, leaveAt)
			}
			attendance.Evaluate(&record, cfg)
			rows = append(rows, record)
		}
	}
	if err := tx.CreateInBatches(&rows, 500).Error; err != nil {
		return total, err
	}
	total.attendance = len(rows)
	reviewed := web.Ptr(disputed.AddDate(0, 0, 1).Add(4 * time.Hour))
	corrections := []attendance.AttendanceCorrection{
		{EmployeeID: ids["putri"], Date: recent, CheckOut: clock(recent, end+10), Status: "PENDING",
			Reason: "Lupa check-out karena rapat dengan klien sampai sore"},
		{EmployeeID: ids["siti"], Date: missed, CheckIn: clock(missed, start-5), CheckOut: clock(missed, end+5), Status: "PENDING",
			Reason: "Aplikasi tidak bisa dibuka di ponsel, saya hadir sepanjang hari"},
		{EmployeeID: ids["yudi"], Date: disputed, CheckIn: clock(disputed, start), Status: "REJECTED", ReviewedByID: web.Ptr(ids["rina"]), ReviewedAt: reviewed,
			RejectionReason: web.Ptr("Kartu akses mencatat Anda masuk setelah jam kerja dimulai"), Reason: "Sudah di kantor sejak pagi tetapi lupa check-in"},
	}
	for index := range corrections {
		corrections[index].ID = uuid.NewString()
	}
	if err := tx.Create(&corrections).Error; err != nil {
		return total, err
	}
	total.corrections = len(corrections)
	return total, nil
}

func company(tx *gorm.DB) (settings.CompanySetting, error) {
	cfg, err := settings.Company(tx)
	if err != nil || cfg.CompanyName != "Perusahaan Saya" {
		return cfg, err
	}
	updates := map[string]any{"companyName": "PT Nusantara Sejahtera Digital", "companyCode": "NSD", "npwp": "012345678901000", "phone": "0215550123", "updatedAt": time.Now().UTC()}
	if err := tx.Model(&cfg).Updates(updates).Error; err != nil {
		return cfg, err
	}
	return settings.Company(tx)
}

func profile(p person, sequence int, born, joined time.Time, cfg settings.CompanySetting) employees.Employee {
	genderDigit, day := 1, born.Day()
	if p.gender == "FEMALE" {
		genderDigit, day = 2, born.Day()+40
	}
	nip := fmt.Sprintf("%s%s%d%03d", born.Format("20060102"), joined.Format("200601"), genderDigit, sequence)
	nik := fmt.Sprintf("327301%02d%02d%s%04d", day, int(born.Month()), born.Format("06"), sequence)
	digits := map[string]int{"BCA": 10, "Mandiri": 13, "BNI": 10, "BRI": 15}[p.bank]
	account := fmt.Sprintf("%0*d", digits, int64(sequence)*7919+1234567)
	phone := fmt.Sprintf("0812%08d", 10203040+sequence*1111)
	contactPhone := fmt.Sprintf("0813%08d", 50607080+sequence*2222)
	npwp := fmt.Sprintf("09%013d", int64(sequence)*104729+5000000)
	return employees.Employee{
		Name: p.name, Email: p.email, NIP: web.Ptr(nip), JoinDate: web.Ptr(joined), Status: p.status, EmploymentType: p.employment,
		SalaryBase: p.salary, LeaveQuota: cfg.AnnualLeaveQuota, PTKPStatus: p.ptkp, BPJSKesehatan: true, BPJSKetenagakerjaan: p.employment != "INTERNSHIP",
		Phone: web.Ptr(phone), Address: web.Ptr(p.address), Gender: web.Ptr(p.gender), BirthDate: web.Ptr(born), PlaceOfBirth: web.Ptr(p.place),
		IdentityNumber: web.Ptr(nik), Bio: web.Ptr(p.bio), BankName: web.Ptr(p.bank), BankAccount: web.Ptr(account), BankHolderName: web.Ptr(p.name),
		NPWPNumber: web.Ptr(npwp), EmergencyName: web.Ptr(p.contact), EmergencyPhone: web.Ptr(contactPhone), EmergencyRelation: web.Ptr(p.relation),
		Education: web.Ptr(p.education), Skills: web.Ptr(p.skills), IsProfileComplete: true,
	}
}

func minutes(value string) int {
	hour, minute, _ := strings.Cut(value, ":")
	h, _ := strconv.Atoi(hour)
	m, _ := strconv.Atoi(minute)
	return h*60 + m
}

func nextWorking(day time.Time, off map[time.Time]bool) time.Time {
	for !workday.Working(day, off) {
		day = day.AddDate(0, 0, 1)
	}
	return day
}

func lastWorking(today time.Time, off map[time.Time]bool, back int) time.Time {
	day := today
	for found := 0; found < back; {
		day = day.AddDate(0, 0, -1)
		if workday.Working(day, off) {
			found++
		}
	}
	return day
}
