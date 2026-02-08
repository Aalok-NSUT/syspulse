package main

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

func main() {
	// Get CPU percent
	cpuPercent, _ := cpu.Percent(time.Second, false)

	// Get virtual memory
	vm, _ := mem.VirtualMemory()

	// Formating
	fmt.Printf("CPU: %.1f%% | RAM: %.1f%%\n", cpuPercent[0], vm.UsedPercent)
}
