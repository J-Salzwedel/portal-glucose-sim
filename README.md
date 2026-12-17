![Go Simulation Tests](https://github.com)
# portal-glucose-sim
Portalvenöse Glukosedynamik + Closedloopregelung + Safetyinterlock

# Portalvenous Closed-Loop Glucose Control Simulator

A lightweight, deterministic physiological simulator written in **Go** modeling a closed-loop insulin delivery system driven by **portalvenous enzymatic glucose sensing** via an inductively coupled wearable.

## Clinical & Mathematical Motivation
Conventional Continuous Glucose Monitors (CGMs) measure interstitial fluid in subcutaneous tissue, introducing a physiological lag of **10–15 minutes** behind blood glucose. Measuring directly in the portal vein eliminates this diffusion delay and captures postprandial glucose absorption prior to hepatic firstpass extraction, enabling faster, safer closed-loop control.

## Quick Start
```bash
# Run unit & safety interlock tests
go test -v ./...

# Run 3-hour postprandial simulation (including simulated inductive link loss)
go run .
```
