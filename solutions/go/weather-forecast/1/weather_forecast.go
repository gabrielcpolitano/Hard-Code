// Package weather provides tools to show wather
// current location with current condition.
package weather


var (
    // CurrentCondition is the current condtion.
	CurrentCondition string
    // CurrentLocation is the currrent location.
	CurrentLocation  string
)

// Forecast return current location with the current condition.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
