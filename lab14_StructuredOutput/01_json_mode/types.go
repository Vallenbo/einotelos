package main

// MedicalRecord 医疗记录的 Go 结构体，与 LLM 输出的 JSON 结构对应。
type MedicalRecord struct {
	PatientName  string         `json:"patient_name"`
	Age          int            `json:"age"`
	Gender       string         `json:"gender"`
	Symptoms     []string       `json:"symptoms"`
	Diagnosis    string         `json:"diagnosis"`
	Prescription []Prescription `json:"prescription"`
}

type Prescription struct {
	Name      string `json:"name"`
	Dosage    string `json:"dosage"`
	Frequency string `json:"frequency"`
	Duration  string `json:"duration"`
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
