package testutils

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

/*
Returns the current value of the counter with the given name and labels from the given Prometheus gatherer.
Returns 0 if the counter has no data for the labels yet.
*/
func GetCounterValue(t *testing.T, gatherer prometheus.Gatherer, name string, labels map[string]string) float64 {
	t.Helper()

	families, err := gatherer.Gather()
	if err != nil {
		t.Fatalf("Failed to gather metrics: %v", err)
	}

	for _, family := range families {
		if family.GetName() != name {
			continue
		}

		for _, metric := range family.GetMetric() {
			if labelsMatch(metric.GetLabel(), labels) {
				return metric.GetCounter().GetValue()
			}
		}
	}

	return 0
}

// Checks whether the label pairs contain exactly the given labels.
func labelsMatch[T interface {
	GetName() string
	GetValue() string
}](pairs []T, labels map[string]string) bool {
	if len(pairs) != len(labels) {
		return false
	}

	for _, pair := range pairs {
		value, ok := labels[pair.GetName()]
		if !ok || value != pair.GetValue() {
			return false
		}
	}

	return true
}
