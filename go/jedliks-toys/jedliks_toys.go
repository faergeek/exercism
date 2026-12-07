package jedlik

import "fmt"

// Drive updates the number of meters driven based on speed, and reduces the
// battery according to batteryDrain.
func (c *Car) Drive() {
	if c.battery < c.batteryDrain {
		return
	}

	c.battery -= c.batteryDrain
	c.distance += c.speed
}

// DisplayDistance returns the distance to display on the LED display.
func (c *Car) DisplayDistance() string {
	return fmt.Sprintf("Driven %d meters", c.distance)
}

// DisplayBattery returns the battery percentage to display on the LED display.
func (c *Car) DisplayBattery() string {
	return fmt.Sprintf("Battery at %d%%", c.battery)
}

// CanFinish returns a boolean indicating whether the car can finish the race
// on a track that's trackDistance long.
func (c *Car) CanFinish(trackDistance int) bool {
	return c.battery/c.batteryDrain*c.speed >= trackDistance
}
