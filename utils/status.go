package utils

// InferStatusFromVoltage returns "on" if voltage > 0, else "off".
func InferStatusFromVoltage(voltage float64) string {
	if voltage > 0 {
		return "on"
	}
	return "off"
}
