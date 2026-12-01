package main

type unit struct {
	name, description string
}

type job struct {
	name   string
	salary int32
}

type holiday struct {
	date, name string
}

type person struct {
	key, name, email, role, department, position, manager string
	gender, status, employment, ptkp                      string
	born, joined                                          string
	joinedDaysAgo                                         int
	salary                                                int32
	place, address, bank, education, skills, bio          string
	contact, relation                                     string
}

var departments = []unit{
	{"Direksi", "Pimpinan dan arah bisnis perusahaan"},
	{"Sumber Daya Manusia", "Rekrutmen, administrasi karyawan, dan penggajian"},
	{"Keuangan", "Akuntansi, pajak, dan anggaran"},
	{"Teknologi Informasi", "Pengembangan aplikasi dan infrastruktur"},
	{"Operasional", "Layanan pelanggan dan operasional harian"},
	{"Pemasaran", "Promosi, kemitraan, dan penjualan"},
}

var positions = []job{
	{"Chief Executive Officer", 35000000},
	{"HR Manager", 15000000},
	{"HR Staff", 7500000},
	{"Finance Manager", 16000000},
	{"Accounting Staff", 7000000},
	{"Lead Developer", 18000000},
	{"Software Engineer", 11000000},
	{"Operations Manager", 13000000},
	{"Customer Service", 5500000},
	{"Marketing Manager", 14000000},
	{"Marketing Staff", 6500000},
}

var holidays = []holiday{
	{"2026-01-01", "Tahun Baru 2026 Masehi"},
	{"2026-05-01", "Hari Buruh Internasional"},
	{"2026-06-01", "Hari Lahir Pancasila"},
	{"2026-08-17", "Hari Kemerdekaan Republik Indonesia"},
	{"2026-12-25", "Hari Raya Natal"},
	{"2027-01-01", "Tahun Baru 2027 Masehi"},
}

var people = []person{
	{key: "budi", name: "Budi Santoso", email: "budi.santoso@ems.test", role: "MANAGER", department: "Direksi", position: "Chief Executive Officer",
		gender: "MALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K3", born: "1978-04-12", joined: "2019-03-01", salary: 35000000,
		place: "Jakarta", address: "Jl. Kemang Raya No. 18, Jakarta Selatan", bank: "BCA", education: "S2 Manajemen Bisnis - Universitas Indonesia (2002 - 2004)",
		skills: "Kepemimpinan, Strategi bisnis, Negosiasi", bio: "Memimpin perusahaan sejak berdiri.", contact: "Ratna Santoso", relation: "Pasangan"},
	{key: "sari", name: "Sari Wulandari", email: "sari.wulandari@ems.test", role: "HR", department: "Sumber Daya Manusia", position: "HR Manager", manager: "budi",
		gender: "FEMALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K1", born: "1987-09-23", joined: "2020-06-15", salary: 15500000,
		place: "Bandung", address: "Jl. Dago Asri No. 7, Bandung", bank: "Mandiri", education: "S1 Psikologi - Universitas Padjadjaran (2005 - 2009)",
		skills: "Rekrutmen, Hubungan industrial, Penggajian", bio: "Mengurus kebijakan dan administrasi karyawan.", contact: "Hendra Wibisono", relation: "Pasangan"},
	{key: "rizky", name: "Rizky Ramadhan", email: "rizky.ramadhan@ems.test", role: "HR", department: "Sumber Daya Manusia", position: "HR Staff", manager: "sari",
		gender: "MALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "TK0", born: "1996-01-30", joined: "2023-02-01", salary: 7500000,
		place: "Bekasi", address: "Jl. Ahmad Yani No. 21, Bekasi", bank: "BNI", education: "S1 Manajemen SDM - Universitas Negeri Jakarta (2014 - 2018)",
		skills: "Administrasi karyawan, Microsoft Excel", bio: "Mengelola data absensi dan cuti karyawan.", contact: "Siti Ramadhan", relation: "Orang Tua"},
	{key: "dewi", name: "Dewi Lestari", email: "dewi.lestari@ems.test", role: "MANAGER", department: "Keuangan", position: "Finance Manager", manager: "budi",
		gender: "FEMALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K0", born: "1985-11-05", joined: "2020-09-01", salary: 16000000,
		place: "Semarang", address: "Jl. Pemuda No. 45, Semarang", bank: "BCA", education: "S1 Akuntansi - Universitas Diponegoro (2003 - 2007)",
		skills: "Akuntansi, Perpajakan, Penganggaran", bio: "Bertanggung jawab atas laporan keuangan perusahaan.", contact: "Agung Prasetya", relation: "Pasangan"},
	{key: "agus", name: "Agus Setiawan", email: "agus.setiawan@ems.test", role: "EMPLOYEE", department: "Keuangan", position: "Accounting Staff", manager: "dewi",
		gender: "MALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K1", born: "1993-07-14", joined: "2022-04-11", salary: 7200000,
		place: "Bogor", address: "Jl. Pajajaran No. 88, Bogor", bank: "BRI", education: "D3 Akuntansi - Politeknik Negeri Jakarta (2011 - 2014)",
		skills: "Jurnal umum, Rekonsiliasi bank", bio: "Mencatat transaksi dan rekonsiliasi bulanan.", contact: "Lina Setiawan", relation: "Pasangan"},
	{key: "andi", name: "Andi Pratama", email: "andi.pratama@ems.test", role: "MANAGER", department: "Teknologi Informasi", position: "Lead Developer", manager: "budi",
		gender: "MALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K1", born: "1990-03-15", joined: "2021-01-04", salary: 18000000,
		place: "Bandung", address: "Jl. Kenanga No. 12, Bandung", bank: "BCA", education: "S1 Teknik Informatika - Institut Teknologi Bandung (2008 - 2012)",
		skills: "Go, Vue, PostgreSQL, Arsitektur sistem", bio: "Memimpin tim pengembangan aplikasi internal.", contact: "Rina Pratama", relation: "Pasangan"},
	{key: "putri", name: "Putri Maharani", email: "putri.maharani@ems.test", role: "EMPLOYEE", department: "Teknologi Informasi", position: "Software Engineer", manager: "andi",
		gender: "FEMALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "TK0", born: "1997-05-02", joined: "2022-08-01", salary: 11500000,
		place: "Yogyakarta", address: "Jl. Kaliurang Km 5 No. 3, Yogyakarta", bank: "Mandiri", education: "S1 Ilmu Komputer - Universitas Gadjah Mada (2015 - 2019)",
		skills: "Vue, TypeScript, Pengujian aplikasi", bio: "Fokus di aplikasi web dan pengalaman pengguna.", contact: "Bambang Haryanto", relation: "Orang Tua"},
	{key: "hendra", name: "Hendra Wijaya", email: "hendra.wijaya@ems.test", role: "EMPLOYEE", department: "Teknologi Informasi", position: "Software Engineer", manager: "andi",
		gender: "MALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "TK1", born: "1995-12-19", joined: "2023-07-17", salary: 11000000,
		place: "Surabaya", address: "Jl. Darmo Permai No. 9, Surabaya", bank: "BNI", education: "S1 Sistem Informasi - Institut Teknologi Sepuluh Nopember (2013 - 2017)",
		skills: "Go, Docker, Linux", bio: "Mengurus layanan backend dan deployment.", contact: "Maria Wijaya", relation: "Saudara Kandung"},
	{key: "nadia", name: "Nadia Putri", email: "nadia.putri@ems.test", role: "EMPLOYEE", department: "Teknologi Informasi", position: "Software Engineer", manager: "andi",
		gender: "FEMALE", status: "PROBATION", employment: "FULL_TIME", ptkp: "TK0", born: "2000-08-08", joinedDaysAgo: 45, salary: 9500000,
		place: "Malang", address: "Jl. Soekarno Hatta No. 25, Malang", bank: "BCA", education: "S1 Teknik Informatika - Universitas Brawijaya (2018 - 2022)",
		skills: "JavaScript, SQL", bio: "Karyawan baru di tim pengembangan.", contact: "Sri Rahayu", relation: "Orang Tua"},
	{key: "bayu", name: "Bayu Saputra", email: "bayu.saputra@ems.test", role: "MANAGER", department: "Operasional", position: "Operations Manager", manager: "budi",
		gender: "MALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K2", born: "1986-02-27", joined: "2021-05-10", salary: 13000000,
		place: "Tangerang", address: "Jl. Gatot Subroto No. 60, Tangerang", bank: "Mandiri", education: "S1 Manajemen - Universitas Trisakti (2004 - 2008)",
		skills: "Manajemen tim, Layanan pelanggan", bio: "Menjaga kualitas layanan pelanggan setiap hari.", contact: "Indah Saputra", relation: "Pasangan"},
	{key: "siti", name: "Siti Aminah", email: "siti.aminah@ems.test", role: "EMPLOYEE", department: "Operasional", position: "Customer Service", manager: "bayu",
		gender: "FEMALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "K0", born: "1995-10-10", joined: "2022-11-01", salary: 5800000,
		place: "Depok", address: "Jl. Margonda Raya No. 101, Depok", bank: "BRI", education: "D3 Administrasi Bisnis - Universitas Indonesia (2013 - 2016)",
		skills: "Komunikasi, Penanganan keluhan", bio: "Melayani pertanyaan pelanggan lewat telepon dan chat.", contact: "Ahmad Fauzi", relation: "Pasangan"},
	{key: "dimas", name: "Dimas Prasetyo", email: "dimas.prasetyo@ems.test", role: "EMPLOYEE", department: "Operasional", position: "Customer Service", manager: "bayu",
		gender: "MALE", status: "PROBATION", employment: "FULL_TIME", ptkp: "TK0", born: "1999-06-21", joinedDaysAgo: 120, salary: 5500000,
		place: "Cirebon", address: "Jl. Siliwangi No. 14, Cirebon", bank: "BNI", education: "SMA/SMK Administrasi Perkantoran - SMK Negeri 1 Cirebon (2014 - 2017)",
		skills: "Komunikasi, Microsoft Office", bio: "Masa percobaannya sudah selesai dan menunggu diaktifkan.", contact: "Wati Prasetyo", relation: "Orang Tua"},
	{key: "rina", name: "Rina Kurniawati", email: "rina.kurniawati@ems.test", role: "MANAGER", department: "Pemasaran", position: "Marketing Manager", manager: "budi",
		gender: "FEMALE", status: "ACTIVE", employment: "FULL_TIME", ptkp: "TK0", born: "1989-01-17", joined: "2021-08-02", salary: 14000000,
		place: "Medan", address: "Jl. Gatot Subroto No. 33, Medan", bank: "BCA", education: "S1 Ilmu Komunikasi - Universitas Sumatera Utara (2007 - 2011)",
		skills: "Pemasaran digital, Kemitraan, Analisis pasar", bio: "Mengatur kampanye dan kerja sama mitra.", contact: "Joko Kurniawan", relation: "Saudara Kandung"},
	{key: "yudi", name: "Yudi Hartono", email: "yudi.hartono@ems.test", role: "EMPLOYEE", department: "Pemasaran", position: "Marketing Staff", manager: "rina",
		gender: "MALE", status: "ACTIVE", employment: "CONTRACT", ptkp: "TK0", born: "1998-04-04", joined: "2024-01-15", salary: 6500000,
		place: "Solo", address: "Jl. Slamet Riyadi No. 120, Surakarta", bank: "Mandiri", education: "S1 Manajemen Pemasaran - Universitas Sebelas Maret (2016 - 2020)",
		skills: "Media sosial, Desain konten", bio: "Mengelola konten media sosial perusahaan.", contact: "Sutrisno", relation: "Orang Tua"},
	{key: "melati", name: "Melati Anggraini", email: "melati.anggraini@ems.test", role: "EMPLOYEE", department: "Pemasaran", position: "Marketing Staff", manager: "rina",
		gender: "FEMALE", status: "ACTIVE", employment: "INTERNSHIP", ptkp: "TK0", born: "2003-09-12", joined: "2026-08-03", salary: 3500000,
		place: "Bandung", address: "Jl. Cihampelas No. 77, Bandung", bank: "BCA", education: "S1 Ilmu Komunikasi - Universitas Padjadjaran (2021 - 2025)",
		skills: "Copywriting, Riset pasar", bio: "Mahasiswa magang di tim pemasaran.", contact: "Sri Anggraini", relation: "Orang Tua"},
	{key: "teguh", name: "Teguh Wibowo", email: "teguh.wibowo@ems.test", role: "EMPLOYEE", department: "Keuangan", position: "Accounting Staff", manager: "dewi",
		gender: "MALE", status: "RESIGNED", employment: "FULL_TIME", ptkp: "K1", born: "1990-11-28", joined: "2020-02-03", salary: 7000000,
		place: "Purwokerto", address: "Jl. Jenderal Soedirman No. 5, Purwokerto", bank: "BRI", education: "S1 Akuntansi - Universitas Jenderal Soedirman (2008 - 2012)",
		skills: "Akuntansi biaya", bio: "Sudah tidak bekerja di perusahaan.", contact: "Ani Wibowo", relation: "Pasangan"},
}
