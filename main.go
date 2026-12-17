package main

import (
"fmt"
"math"
)

// PatientState beschreibt die gekoppelten Differentialgleichungen (vereinfachtes Kompartmentmodell)
type PatientState struct {
PortalGlucose float64 // G_pv: Portalvenöse Glukose (mg/dL) - reagiert sofort auf Mahlzeiten
SubcutGlucose float64 // G_sc: Subkutane Glukose (mg/dL) - klassisches CGM mit ~12 Min. Verzögerung
InsulinAction float64 // X: Wirksames Insulin im Gewebe (1/min)
}

// Step berechnet einen Zeitschritt dt (in Minuten) via Eulerverfahren
func (p *PatientState) Step(dt, mealAppearance, insulinRate float64) {
const (
basalGlucose    = 95.0  // Zielnüchternglukose (mg/dL)
p1              = 0.015 // Glukoseeigenclearance (1/min)
p2              = 0.03  // Insulinabklingrate (1/min)
p3              = 0.00015
subcutDelayTime = 12.0 // Physiologischer Lag ins Subkutangewebe (Minuten)
)

// dG_pv/dt: Portalvenöser Anstieg durch Mahlzeit minus hepatische/periphere Aufnahme
dGpv := -p1*(p.PortalGlucose-basalGlucose) - p.InsulinAction*p.PortalGlucose + mealAppearance
// dX/dt: Insulinwirkdynamik
dX := -p2*p.InsulinAction + p3*(insulinRate-1.0)
// dG_sc/dt: Verzögerte Diffusion vom Blut ins Subkutangewebe
dGsc := (p.PortalGlucose - p.SubcutGlucose) / subcutDelayTime

p.PortalGlucose += dGpv * dt
p.InsulinAction += dX * dt
p.SubcutGlucose += dGsc * dt
}

// ComputeInsulin berechnet die Insulinrate inkl. Safetyinterlock bei induktivem Verbindungsabbruch
func ComputeInsulin(measuredGlucose float64, inductiveLinkOK bool) float64 {
const (
targetGlucose = 100.0
basalRate     = 1.0 // Basale Insulinzufuhr (U/h)
kp            = 0.06
)

// SAFETY INTERLOCK: Bei Abreißen der induktiven Stentkopplung sofort zurück auf Basalrate
if !inductiveLinkOK || measuredGlucose <= 0 {
return basalRate
}

// Hypoglykämie-Schutz
if measuredGlucose < 75.0 {
return 0.0
}

// Proportionaler Closedloopregler auf Basis der schnellen portalvenösen Glukose
rate := basalRate + kp*(measuredGlucose-targetGlucose)
return math.Max(0.0, math.Min(rate, 8.0)) // Begrenzung auf max. 8 U/h
}

func main() {
patient := PatientState{PortalGlucose: 95.0, SubcutGlucose: 95.0}
dt := 1.0 // 1 Minute pro Schritt

fmt.Println("Min | Portal_Gluc(mg/dL) | Subcut_Gluc(mg/dL) | Link_OK | Insulin(U/h)")
fmt.Println("-----------------------------------------------------------------------")

for min := 0; min <= 180; min++ {
// Mahlzeit bei Minute 20 (schneller portalvenöser Glukoseeinstrom)
meal := 0.0
if min >= 20 && min <= 45 {
meal = 3.5
}

// Simulierter induktiver Verbindungsabbruch (Wearable verrutscht) von Min 90 bis 105
linkOK := !(min >= 90 && min <= 105)

insulin := ComputeInsulin(patient.PortalGlucose, linkOK)
patient.Step(dt, meal, insulin)

if min%15 == 0 {
fmt.Printf("%3d | %18.1f | %18.1f | %7t | %12.2f\n",
min, patient.PortalGlucose, patient.SubcutGlucose, linkOK, insulin)
}
}
}
