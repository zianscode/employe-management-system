export interface OnboardingFormData {
  phone: string;
  gender: string;
  placeOfBirth: string;
  birthDate: string;
  address: string;
  identityNumber: string;
  npwpNumber: string;
  bankName: string;
  bankAccount: string;
  bankHolderName: string;
  emergencyName: string;
  emergencyRelation: string;
  emergencyPhone: string;
  eduLevel: string;
  eduMajor: string;
  eduUniv: string;
  eduStartYear: string;
  eduEndYear: string;
  bio: string;
}

export const STEPS = [
  { id: 1, title: "Data pribadi" },
  { id: 2, title: "Identitas dan rekening" },
  { id: 3, title: "Kontak darurat" },
  { id: 4, title: "Pendidikan" },
];

export const COUNTRY_OPTIONS = [
  { code: "+62", name: "Indonesia" },
  { code: "+65", name: "Singapore" },
  { code: "+60", name: "Malaysia" },
  { code: "+63", name: "Philippines" },
  { code: "+84", name: "Vietnam" },
  { code: "+66", name: "Thailand" },
  { code: "+61", name: "Australia" },
];

export const CITIES = [
  "Jakarta",
  "Bogor",
  "Depok",
  "Tangerang",
  "Tangerang Selatan",
  "Bekasi",
  "Bandung",
  "Cimahi",
  "Tasikmalaya",
  "Cirebon",
  "Semarang",
  "Yogyakarta",
  "Surakarta (Solo)",
  "Magelang",
  "Pekalongan",
  "Tegal",
  "Surabaya",
  "Malang",
  "Sidoarjo",
  "Gresik",
  "Kediri",
  "Madiun",
  "Blitar",
  "Pasuruan",
  "Probolinggo",
  "Batu",
  "Banda Aceh",
  "Medan",
  "Binjai",
  "Pematangsiantar",
  "Sibolga",
  "Tanjungbalai",
  "Tebing Tinggi",
  "Padang",
  "Bukittinggi",
  "Pekanbaru",
  "Dumai",
  "Jambi",
  "Palembang",
  "Lubuklinggau",
  "Prabumulih",
  "Bengkulu",
  "Bandar Lampung",
  "Metro",
  "Pangkalpinang",
  "Tanjungpinang",
  "Batam",
  "Denpasar",
  "Mataram",
  "Kupang",
  "Pontianak",
  "Singkawang",
  "Banjarmasin",
  "Banjarbaru",
  "Palangkaraya",
  "Samarinda",
  "Balikpapan",
  "Bontang",
  "Tarakan",
  "Makassar",
  "Gowa",
  "Maros",
  "Parepare",
  "Palopo",
  "Manado",
  "Bitung",
  "Tomohon",
  "Palu",
  "Kendari",
  "Gorontalo",
  "Ambon",
  "Ternate",
  "Jayapura",
  "Sorong",
  "Manokwari"
].sort();

export const SUGGESTED_SKILLS = [
  "React.js", "Next.js", "TypeScript", "Node.js", "Python", 
  "UI/UX Design", "Project Management", "Data Analysis", 
  "Digital Marketing", "HR Management"
];
