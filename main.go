package main

import (
	"fmt"
	"time"
)

func main() {
	emu, _ := NewClockEmulator(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), 12)

	for {
		fmt.Println("SimTime:", emu.Now())
		time.Sleep(1 * time.Second)
	}
}
