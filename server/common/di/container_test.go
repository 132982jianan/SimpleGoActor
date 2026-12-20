package di

import (
	"strings"
	"testing"
)

type sampleListener interface {
	OnPing() string
}

type sampleDepA struct {
	listener sampleListener `inject:""`
	events   *[]string
}

func (sampleDepA *sampleDepA) Name() string { return "DepA" }
func (sampleDepA *sampleDepA) Order() int   { return OrderSession }
func (sampleDepA *sampleDepA) Init() error {
	*sampleDepA.events = append(*sampleDepA.events, "init:DepA")
	return nil
}
func (sampleDepA *sampleDepA) Start() error {
	*sampleDepA.events = append(*sampleDepA.events, "start:DepA")
	return nil
}
func (sampleDepA *sampleDepA) Stop() error {
	*sampleDepA.events = append(*sampleDepA.events, "stop:DepA")
	return nil
}

type sampleDepB struct {
	depA   *sampleDepA `inject:""`
	optDep *sampleOpt  `inject:"optional"`
	events *[]string
}

func (sampleDepB *sampleDepB) OnPing() string { return "pong" }
func (sampleDepB *sampleDepB) Name() string   { return "DepB" }
func (sampleDepB *sampleDepB) Order() int     { return OrderAccount }
func (sampleDepB *sampleDepB) Init() error {
	*sampleDepB.events = append(*sampleDepB.events, "init:DepB")
	return nil
}
func (sampleDepB *sampleDepB) Start() error {
	*sampleDepB.events = append(*sampleDepB.events, "start:DepB")
	return nil
}
func (sampleDepB *sampleDepB) Stop() error {
	*sampleDepB.events = append(*sampleDepB.events, "stop:DepB")
	return nil
}

type sampleOpt struct{}

type sampleActorHandler struct {
	depA   *sampleDepA `inject:""`
	events *[]string
}

func (sampleActorHandler *sampleActorHandler) RegisterActorHandlers() {
	*sampleActorHandler.events = append(*sampleActorHandler.events, "actorHandler:"+sampleActorHandler.depA.listener.OnPing())
}

func TestContainerUnexportedFieldsInterfaceCycleAndLifecycleOrder(t *testing.T) {
	var events []string
	depA := &sampleDepA{events: &events}
	depB := &sampleDepB{events: &events}
	actorHandler := &sampleActorHandler{events: &events}

	container := NewContainer()
	container.Provide(depA, depB, actorHandler)

	if err := container.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if depB.depA != depA {
		t.Fatalf("expected unexported field depB.depA to be injected")
	}
	if depA.listener == nil || depA.listener.OnPing() != "pong" {
		t.Fatalf("expected unexported interface field depA.listener to be injected")
	}
	if depB.optDep != nil {
		t.Fatalf("expected optional dependency to stay nil when not provided")
	}

	container.Stop()

	expectedEvents := []string{
		"init:DepB",
		"init:DepA",
		"actorHandler:pong",
		"start:DepB",
		"start:DepA",
		"stop:DepA",
		"stop:DepB",
	}
	if strings.Join(events, ",") != strings.Join(expectedEvents, ",") {
		t.Fatalf("unexpected lifecycle order:\nwant: %v\ngot:  %v", expectedEvents, events)
	}
}

type invalidTagBean struct {
	dep *sampleOpt `inject:"opt"`
}

func TestContainerRejectsInvalidInjectTag(t *testing.T) {
	container := NewContainer()
	container.Provide(&invalidTagBean{}, &sampleOpt{})

	err := container.Inject()
	if err == nil || !strings.Contains(err.Error(), "unsupported inject tag") {
		t.Fatalf("expected invalid inject tag error, got %v", err)
	}
}

type missingDepBean struct {
	missing *sampleOpt `inject:""`
}

func TestContainerRejectsMissingDependency(t *testing.T) {
	container := NewContainer()
	container.Provide(&missingDepBean{})

	err := container.Inject()
	if err == nil || !strings.Contains(err.Error(), "missing bean") {
		t.Fatalf("expected missing bean error, got %v", err)
	}
}

type dupImpl1 struct{}
type dupImpl2 struct{}

func (*dupImpl1) OnPing() string { return "1" }
func (*dupImpl2) OnPing() string { return "2" }

type needListenerBean struct {
	listener sampleListener `inject:""`
}

func TestContainerRejectsAmbiguousInterface(t *testing.T) {
	container := NewContainer()
	container.Provide(&dupImpl1{}, &dupImpl2{}, &needListenerBean{})

	err := container.Inject()
	if err == nil || !strings.Contains(err.Error(), "ambiguous interface") {
		t.Fatalf("expected ambiguous interface error, got %v", err)
	}
}
