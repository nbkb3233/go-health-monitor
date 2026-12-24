package main

import "testing"

func TestIsHealthy(t *testing.T) {
	if !isHealthy(200) {
		t.Error("200 should be healthy")
	}

	if isHealthy(503) {
		t.Error("503 should be unhealthy")
	}
}
