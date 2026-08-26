package run

import (
	"fmt"
	"testing"

	"github.com/wyw14/cry-148/internal/model"
)

func routeForVersion(version uint64) model.Route {
	return model.Route{
		Version:     version,
		Inlet:       fmt.Sprintf("in-%d", version),
		Compartment: fmt.Sprintf("room-%d", version),
		Outlet:      fmt.Sprintf("out-%d", version),
		Bypass:      version%2 == 0,
	}
}

func consistentRoute(route model.Route) bool {
	expected := routeForVersion(route.Version)
	return route.Inlet == expected.Inlet && route.Compartment == expected.Compartment && route.Outlet == expected.Outlet && route.Bypass == expected.Bypass
}

func TestRouteSnapshotNeverMixesTopologyVersions(t *testing.T) {
	publisher := NewRoutePublisher(routeForVersion(1))
	done := make(chan struct{})
	go func() {
		for version := uint64(2); version <= 40; version++ {
			publisher.Publish(routeForVersion(version))
		}
		close(done)
	}()
	for {
		if snapshot := publisher.Snapshot(); !consistentRoute(snapshot) {
			t.Fatalf("mixed topology snapshot: %#v", snapshot)
		}
		select {
		case <-done:
			if snapshot := publisher.Snapshot(); !consistentRoute(snapshot) {
				t.Fatalf("mixed final topology snapshot: %#v", snapshot)
			}
			return
		default:
		}
	}
}
