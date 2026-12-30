package tui

import (
	"testing"

	"github.com/j4y-w4lk3r/rui/internal/livebox"
)

func TestWiFiStartupRepairShortcut(t *testing.T) {
	off := false
	m := Model{
		current: tabServices, focus: focusTab,
		info:  &livebox.DeviceInfo{SoftwareVersion: "SGF10-pl-02.02.03.11"},
		wifi:  &livebox.WiFiStatus{Enabled: true, Status: true, TargetStatus: true},
		power: &livebox.PowerProfileSummary{WiFiOnBoot: &off},
	}
	if _, cmd := m.handleKey(key('w')); cmd == nil {
		t.Fatal("expected repair to be available for a temporary recovery")
	}
	m.wifi.TargetStatus = false
	if _, cmd := m.handleKey(key('w')); cmd != nil {
		t.Fatal("repair must be unavailable while Wi-Fi is shutting down")
	}
	m.wifi.TargetStatus = true
	m.wifi.SchedulingEnabled = true
	if _, cmd := m.handleKey(key('w')); cmd != nil {
		t.Fatal("repair must leave a Wi-Fi schedule alone")
	}
	m.wifi.SchedulingEnabled = false
	m.info.SoftwareVersion = "ARF7-pl-01.01.05.27"
	if _, cmd := m.handleKey(key('w')); cmd != nil {
		t.Fatal("repair must not run on FunBox 7")
	}
}
