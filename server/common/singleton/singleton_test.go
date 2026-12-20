package singleton

import "testing"

type sampleService struct {
	name string
}

func TestRegisterAndGetSingleton(t *testing.T) {
	Reset()
	defer Reset()

	if _, ok := TryGet[*sampleService](); ok {
		t.Fatalf("expected unregistered singleton to return false")
	}

	svc := &sampleService{name: "gomoku"}
	Register(svc)

	got := Get[*sampleService]()
	if got != svc || got.name != "gomoku" {
		t.Fatalf("unexpected singleton instance: %+v", got)
	}
}
