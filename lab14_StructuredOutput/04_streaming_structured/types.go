package main

type MedicalRecord struct {
	PatientName string       `json:"patient_name"`
	Age         int          `json:"age"`
	Gender      string       `json:"gender"`
	Diagnosis   string       `json:"diagnosis"`
	Medications []Medication `json:"medications"`
}

type Medication struct {
	Name   string `json:"name"`
	Dosage string `json:"dosage"`
}
