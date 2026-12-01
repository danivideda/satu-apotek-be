package main

// productTemplate is used only for seeding.
type productTemplate struct {
	Name          string
	CategoryCode  string // OB | OK | OBT
	BaseUnitLabel string // TBL, CAP, BTL, SCH, ...
	MinStock      int32
	BaseSellPrice string // in IDR, as string
	SKUPrefix     string
}

// productTemplates holds ~100 common Indonesian pharmacy medicines.
// Each pharmacy will randomly pick 50 of these.
var productTemplates = []productTemplate{
	// ===== Analgesic / Antipiretik =====
	{"Paracetamol 500 mg", "OB", "TBL", 80, "1500", "PRC-500"},
	{"Paracetamol 650 mg", "OB", "TBL", 60, "2000", "PRC-650"},
	{"Paracetamol Sirup 120 mg/5 ml", "OB", "BTL", 40, "12000", "PRC-SYR"},
	{"Ibuprofen 200 mg", "OB", "TBL", 50, "2500", "IBU-200"},
	{"Ibuprofen 400 mg", "OB", "TBL", 40, "3500", "IBU-400"},
	{"Asam Mefenamat 500 mg", "OBT", "TBL", 45, "3000", "MEF-500"},
	{"Natrium Diklofenak 50 mg", "OK", "TBL", 30, "4000", "DIC-50"},
	{"Meloxicam 7.5 mg", "OK", "TBL", 25, "5500", "MLX-75"},
	{"Meloxicam 15 mg", "OK", "TBL", 20, "7500", "MLX-15"},
	{"Tramadol 50 mg", "OK", "CAP", 15, "8000", "TRM-50"},

	// ===== Antibiotik =====
	{"Amoxicillin 500 mg", "OK", "CAP", 40, "3500", "AMX-500"},
	{"Amoxicillin 250 mg", "OK", "CAP", 50, "2500", "AMX-250"},
	{"Amoxicillin Sirup 125 mg/5 ml", "OK", "BTL", 25, "18000", "AMX-SYR"},
	{"Ampicillin 500 mg", "OK", "CAP", 30, "3000", "AMP-500"},
	{"Cefadroxil 500 mg", "OK", "CAP", 25, "6000", "CFD-500"},
	{"Cefixime 100 mg", "OK", "CAP", 20, "9000", "CFX-100"},
	{"Ciprofloxacin 500 mg", "OK", "TBL", 25, "4500", "CIP-500"},
	{"Azithromycin 500 mg", "OK", "TBL", 20, "12000", "AZI-500"},
	{"Metronidazole 500 mg", "OK", "TBL", 35, "2500", "MTZ-500"},
	{"Clindamycin 300 mg", "OK", "CAP", 20, "7000", "CLI-300"},

	// ===== Batuk, Pilek, Flu =====
	{"OBH Combi Batuk Berdahak", "OBT", "BTL", 30, "18000", "OBH-COM"},
	{"OBH Combi Batuk Kering", "OBT", "BTL", 30, "18000", "OBH-DRY"},
	{"Komix", "OB", "SCH", 60, "2500", "KMX-1"},
	{"Siladex", "OBT", "BTL", 25, "22000", "SLD-1"},
	{"Vicks Formula 44", "OBT", "BTL", 20, "25000", "VCK-44"},
	{"Decolgen", "OBT", "TBL", 50, "1800", "DCL-1"},
	{"Procold", "OBT", "TBL", 45, "2000", "PRC-1"},
	{"Bodrex Flu & Batuk", "OB", "TBL", 55, "2200", "BDX-FLU"},
	{"Mixagrip", "OBT", "TBL", 40, "1900", "MXG-1"},
	{"Panadol Cold & Flu", "OBT", "TBL", 35, "3500", "PND-CF"},

	// ===== Vitamin & Suplemen =====
	{"Vitamin C 1000 mg", "OB", "TBL", 50, "2500", "VTC-1000"},
	{"Vitamin C 500 mg", "OB", "TBL", 60, "1500", "VTC-500"},
	{"Vitamin B Complex", "OB", "TBL", 45, "3000", "VTB-COM"},
	{"Vitamin B12 500 mcg", "OB", "TBL", 40, "4000", "VTB-12"},
	{"Vitamin D3 1000 IU", "OB", "TBL", 35, "5000", "VTD-1000"},
	{"Multivitamin", "OB", "TBL", 50, "4500", "MLT-1"},
	{"Zinc 20 mg", "OB", "TBL", 40, "3500", "ZNC-20"},
	{"Calcium + Vitamin D", "OB", "TBL", 30, "6000", "CAL-D"},
	{"Fish Oil Omega-3", "OB", "CAP", 25, "8000", "OMG-3"},
	{"Probiotik", "OB", "CAP", 20, "12000", "PRB-1"},

	// ===== Lambung & Pencernaan =====
	{"Antasida Doen", "OB", "TBL", 70, "1200", "ANT-DOE"},
	{"Promag", "OB", "TBL", 60, "1500", "PMG-1"},
	{"Omeprazole 20 mg", "OK", "CAP", 40, "4000", "OMP-20"},
	{"Lansoprazole 30 mg", "OK", "CAP", 30, "5500", "LSP-30"},
	{"Ranitidine 150 mg", "OK", "TBL", 35, "2500", "RAN-150"},
	{"Sucralfate", "OK", "BTL", 20, "35000", "SCF-1"},
	{"Loperamide 2 mg", "OBT", "TBL", 50, "1500", "LOP-2"},
	{"Oralit", "OB", "SCH", 80, "1500", "ORL-1"},
	{"New Diatabs", "OB", "TBL", 45, "2000", "NDT-1"},
	{"Entrostop", "OB", "TBL", 40, "2200", "ENT-1"},

	// ===== Alergi =====
	{"CTM 4 mg", "OBT", "TBL", 100, "500", "CTM-4"},
	{"Cetirizine 10 mg", "OB", "TBL", 50, "2500", "CTR-10"},
	{"Loratadine 10 mg", "OB", "TBL", 45, "3000", "LRT-10"},
	{"Chlorpheniramine Maleate", "OBT", "TBL", 60, "800", "CPM-1"},
	{"Dexchlorpheniramine", "OBT", "TBL", 40, "1200", "DEX-1"},

	// ===== Saluran Napas =====
	{"Salbutamol 2 mg", "OK", "TBL", 30, "2000", "SLB-2"},
	{"Salbutamol 4 mg", "OK", "TBL", 25, "2500", "SLB-4"},
	{"Theophylline 125 mg", "OK", "TBL", 20, "3000", "THP-125"},
	{"Ambroxol 30 mg", "OB", "TBL", 45, "2500", "AMB-30"},
	{"Bromhexine 8 mg", "OB", "TBL", 40, "2000", "BRM-8"},
	{"Acetylcysteine 200 mg", "OB", "CAP", 35, "4000", "ACC-200"},

	// ===== Kulit & Antiseptik =====
	{"Betadine 30 ml", "OB", "BTL", 25, "22000", "BTD-30"},
	{"Betadine 60 ml", "OB", "BTL", 15, "38000", "BTD-60"},
	{"Povidone Iodine 10%", "OB", "BTL", 20, "15000", "PVI-10"},
	{"Hidrogen Peroksida 3%", "OB", "BTL", 30, "8000", "H2O2-3"},
	{"Alkohol 70%", "OB", "BTL", 40, "10000", "ALC-70"},
	{"Gentamicin Cream", "OK", "TUBE", 20, "18000", "GNT-CRM"},
	{"Hydrocortisone Cream", "OK", "TUBE", 25, "15000", "HDC-CRM"},
	{"Ketoconazole Cream", "OK", "TUBE", 20, "22000", "KTC-CRM"},
	{"Miconazole Cream", "OB", "TUBE", 25, "16000", "MCZ-CRM"},
	{"Calamine Lotion", "OB", "BTL", 20, "12000", "CLM-1"},

	// ===== Mata & Telinga =====
	{"Cendo Xitrol", "OK", "DROP", 15, "35000", "CND-XIT"},
	{"Cendo Fenicol", "OK", "DROP", 15, "28000", "CND-FEN"},
	{"Rohto Dryaid", "OB", "DROP", 20, "25000", "RHT-DRY"},
	{"Insto Regular", "OB", "DROP", 25, "15000", "INS-REG"},
	{"Tetes Telinga Otopain", "OK", "DROP", 15, "30000", "OTP-1"},

	// ===== Lain-lain umum =====
	{"Bodrex", "OB", "TBL", 70, "2000", "BDX-1"},
	{"Bodrex Extra", "OB", "TBL", 50, "2500", "BDX-X"},
	{"Panadol", "OB", "TBL", 60, "3000", "PND-1"},
	{"Tempra Sirup", "OB", "BTL", 30, "28000", "TMP-SYR"},
	{"Sanmol Sirup", "OB", "BTL", 35, "15000", "SNM-SYR"},
	{"Neuralgin", "OBT", "TBL", 40, "3500", "NRG-1"},
	{"Oskadon", "OB", "TBL", 55, "1800", "OSK-1"},
	{"Saratoga", "OB", "TBL", 45, "2000", "SRT-1"},
	{"Antimo", "OB", "TBL", 50, "1500", "ATM-1"},
	{"Dramamine", "OB", "TBL", 30, "4000", "DRM-1"},

	// ===== Lain-lain (diabetes, tekanan darah, dll – seed only) =====
	{"Metformin 500 mg", "OK", "TBL", 40, "1500", "MTF-500"},
	{"Glibenclamide 5 mg", "OK", "TBL", 30, "1000", "GLB-5"},
	{"Amlodipine 5 mg", "OK", "TBL", 35, "2500", "AML-5"},
	{"Amlodipine 10 mg", "OK", "TBL", 30, "3500", "AML-10"},
	{"Captopril 25 mg", "OK", "TBL", 40, "1200", "CPT-25"},
	{"Simvastatin 10 mg", "OK", "TBL", 25, "3000", "SMV-10"},
	{"Simvastatin 20 mg", "OK", "TBL", 25, "4500", "SMV-20"},
	{"Allopurinol 100 mg", "OK", "TBL", 30, "2000", "ALP-100"},
	{"Allopurinol 300 mg", "OK", "TBL", 20, "3500", "ALP-300"},
	{"Furosemide 40 mg", "OK", "TBL", 25, "1500", "FRS-40"},
}
