package spaceage

type Planet string

const earthYearInSeconds = 60 * 60 * 24 * 365.25

func Age(seconds float64, planet Planet) float64 {
	var period float64
	switch planet {
	case "Mercury":
		period = 0.2408467
	case "Venus":
		period = 0.61519726
	case "Earth":
		period = 1.0
	case "Mars":
		period = 1.8808158
	case "Jupiter":
		period = 11.862615
	case "Saturn":
		period = 29.447498
	case "Uranus":
		period = 84.016846
	case "Neptune":
		period = 164.79132
	default:
		return -1
	}

	return seconds / earthYearInSeconds / period
}
