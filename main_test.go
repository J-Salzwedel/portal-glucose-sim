package main

import "testing"

// Test 1: Portalvenöse Glukose steigt postprandial schneller als subkutane Glukose
func TestPortalFasterThanSubcutaneous(t *testing.T) {
p := PatientState{PortalGlucose: 95.0, SubcutGlucose: 95.0}
for i := 0; i < 15; i++ {
p.Step(1.0, 3.5, 1.0)
}
if p.PortalGlucose <= p.SubcutGlucose {
t.Errorf("Erwartet PortalGlucose > SubcutGlucose, erhalten %.1f vs %.1f", p.PortalGlucose, p.SubcutGlucose)
}
}

// Test 2: Safetyinterlock greift sofort bei induktivem Verbindungsabbruch
func TestSafetyInterlockOnLinkLoss(t *testing.T) {
rate := ComputeInsulin(220.0, false) // Hohe Glukose, aber Link unterbrochen
if rate != 1.0 {
t.Errorf("Safety-Interlock fehlgeschlagen: erwartet Basalrate 1.0, erhalten %.2f", rate)
}
}

// Test 3: Hypoglykämiestopp schaltet Insulin komplett ab
func TestHypoglycemiaCutoff(t *testing.T) {
rate := ComputeInsulin(68.0, true)
if rate != 0.0 {
t.Errorf("Hypoglykämie-Schutz fehlgeschlagen: erwartet 0.0, erhalten %.2f", rate)
}
}
