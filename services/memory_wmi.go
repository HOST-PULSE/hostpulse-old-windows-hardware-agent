package services

import (
	"fmt"
	"strings"

	"github.com/yusufpapurcu/wmi"
)

type MemorySlotStatus struct {
	SlotLabel           string `json:"slot_label"`
	Manufacturer        string `json:"manufacturer"`
	CapacityGB          uint32 `json:"capacity_gb"`
	SpeedMhz            uint32 `json:"speed_mhz"`
	CorrectableErrors   uint64 `json:"correctable_errors"`
	UncorrectableErrors uint64 `json:"uncorrectable_errors"`
}

type Win32_PhysicalMemory struct {
	BankLabel    string
	Manufacturer string
	Capacity     uint64
	Speed        uint32
}

// GetMemoryHardwareStatus собирает паспортные данные слотов через WMI
func GetMemoryHardwareStatus() []MemorySlotStatus {
	var results []MemorySlotStatus
	var rawData []Win32_PhysicalMemory

	err := wmi.Query("SELECT BankLabel, Manufacturer, Capacity, Speed FROM Win32_PhysicalMemory", &rawData)
	if err != nil {
		fmt.Printf(" [❌ RAM ERROR] Ошибка опроса Win32_PhysicalMemory: %v\n", err)
		return nil
	}

	for _, ram := range rawData {
		gb := uint32(ram.Capacity / (1024 * 1024 * 1024))
		if gb == 0 && ram.Capacity > 0 {
			gb = 1
		}

		manufacturer := strings.TrimSpace(ram.Manufacturer)
		if manufacturer == "" || strings.Contains(strings.ToLower(manufacturer), "unknown") {
			manufacturer = "Unknown"
		}

		slot := strings.TrimSpace(ram.BankLabel)
		if slot == "" {
			slot = "DIMM"
		}

		results = append(results, MemorySlotStatus{
			SlotLabel:           slot,
			Manufacturer:        manufacturer,
			CapacityGB:          gb,
			SpeedMhz:            ram.Speed,
			CorrectableErrors:   0,
			UncorrectableErrors: 0,
		})
	}

	if len(results) > 0 {
		fmt.Printf(" [✅ RAM LOG] Данные по слотам памяти успешно считаны. Слотов: %d\n", len(results))
	}
	return results
}
