package livebox

import "testing"

func TestWiFiOnBoot(t *testing.T) {
	// On SGF10-pl-02.02.03.11 the first two profiles both reported active
	// Wi-Fi after WPS. Only the second one survived a power cycle.
	info := &DeviceInfo{SoftwareVersion: "SGF10-pl-02.02.03.11"}
	wifi := &WiFiStatus{Enabled: true, Status: true, TargetStatus: true}
	for _, tt := range []struct {
		name      string
		profile   string
		restore   bool
		scheduled bool
	}{
		{"running but disabled on boot", `{"Type":"Permanent","Scheduler":{"Type":"None"},"Enable":false,"Activate":true,"Status":true}`, true, false},
		{"saved", `{"Type":"Permanent","Scheduler":{"Type":"None"},"Enable":true,"Activate":true,"Status":true}`, false, false},
		{"unknown startup state", `{"Type":"Permanent","Scheduler":{"Type":"None"},"Activate":true,"Status":true}`, false, false},
		{"inactive profile", `{"Type":"Permanent","Scheduler":{"Type":"None"},"Enable":false,"Activate":false}`, false, false},
		{"weekly schedule", `{"Type":"Scheduled","Scheduler":{"Type":"Weekly"},"Enable":false,"Activate":true}`, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			power, err := decodePowerProfiles([]byte(`{"WiFi":` + tt.profile + `}`))
			if err != nil {
				t.Fatal(err)
			}
			if got := power.CanRestoreWiFiOnBoot(info, wifi); got != tt.restore {
				t.Errorf("restore available = %v, want %v", got, tt.restore)
			}
			if power.WiFiSchedActive != tt.scheduled {
				t.Errorf("schedule active = %v, want %v", power.WiFiSchedActive, tt.scheduled)
			}
		})
	}
}
