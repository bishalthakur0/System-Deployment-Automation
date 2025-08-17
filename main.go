package main

import (
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// getCPUUsage collects CPU usage percentage
func getCPUUsage() (float64, error) {
	cmd := exec.Command("powershell", "-Command", "(Get-Counter '\Processor(_Total)\% Processor Time').CounterSamples.Where({$_.InstanceName -eq '_Total'}).CookedValue")
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("could not get CPU usage: %w", err)
	}
	cpuStr := strings.TrimSpace(string(out))
	cpu, err := strconv.ParseFloat(cpuStr, 64)
	if err != nil {
		return 0, fmt.Errorf("could not parse CPU usage: %w", err)
	}
	return cpu, nil
}

// getMemoryUsage collects memory usage in MB and percentage
func getMemoryUsage() (float64, float64, error) {
	// Get total physical memory in bytes
	cmdTotal := exec.Command("powershell", "-Command", "(Get-WmiObject Win32_ComputerSystem).TotalPhysicalMemory")
	outTotal, errTotal := cmdTotal.Output()
	if errTotal != nil {
		return 0, 0, fmt.Errorf("could not get total memory: %w", errTotal)
	}
	totalMemBytes, err := strconv.ParseFloat(strings.TrimSpace(string(outTotal)), 64)
	if err != nil {
		return 0, 0, fmt.Errorf("could not parse total memory: %w", err)
	}

	// Get free physical memory in bytes
	cmdFree := exec.Command("powershell", "-Command", "(Get-WmiObject Win32_OperatingSystem).FreePhysicalMemory * 1KB")
	outFree, errFree := cmdFree.Output()
	if errFree != nil {
		return 0, 0, fmt.Errorf("could not get free memory: %w", errFree)
	}
	freeMemBytes, err := strconv.ParseFloat(strings.TrimSpace(string(outFree)), 64)
	if err != nil {
		return 0, 0, fmt.Errorf("could not parse free memory: %w", err)
	}

	usedMemBytes := totalMemBytes - freeMemBytes
	usedMemMB := usedMemBytes / (1024 * 1024)
	memPercent := (usedMemBytes / totalMemBytes) * 100

	return usedMemMB, memPercent, nil
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	cpu, err := getCPUUsage()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	memMB, memPercent, err := getMemoryUsage()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "CPU_Usage_Percent=%.2f\n", cpu)
	fmt.Fprintf(w, "Memory_Used_MB=%.2f\n", memMB)
	fmt.Fprintf(w, "Memory_Usage_Percent=%.2f\n", memPercent)
}

func main() {
	// Start HTTP server for metrics exposure
	http.HandleFunc("/metrics", metricsHandler)
	go func() {
		log.Println("Starting metrics server on :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	// Periodically log metrics (for demonstration/CLI)
	for {
		cpu, err := getCPUUsage()
		if err != nil {
			log.Printf("Error getting CPU usage: %v\n", err)
		}
		memMB, memPercent, err := getMemoryUsage()
		if err != nil {
			log.Printf("Error getting memory usage: %v\n", err)
		}

		log.Printf("CPU: %.2f%%, Memory Used: %.2fMB (%.2f%%)\n", cpu, memMB, memPercent)
		time.Sleep(5 * time.Second)
	}
}