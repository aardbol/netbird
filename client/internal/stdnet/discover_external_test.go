package stdnet

import (
	"context"
	"testing"

	"github.com/netbirdio/netbird/client/iface/netstack"
)

type fakeExternalDiscover struct {
	calls int
}

func (f *fakeExternalDiscover) IFaces() (string, error) {
	f.calls++
	return "fakeif0 42 1500 true false false false true | 192.0.2.10/24", nil
}

func TestNewNetWithDiscoverUsesExternalDiscoverInNetstackMode(t *testing.T) {
	t.Setenv(netstack.EnvUseNetstackMode, "true")
	discover := &fakeExternalDiscover{}

	n := NewNetWithDiscover(context.Background(), discover, nil, nil)
	ifaces, err := n.iFaceDiscover.iFaces()
	if err != nil {
		t.Fatalf("iFaces: %v", err)
	}
	if discover.calls != 1 {
		t.Fatalf("external IFaces called %d times, want 1", discover.calls)
	}
	for _, iface := range ifaces {
		if iface.Name == "fakeif0" {
			return
		}
	}
	t.Fatalf("external interface fakeif0 not found in %v", ifaces)
}
