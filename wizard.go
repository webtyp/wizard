package wizard

import (
	"webtyp.com/context"
)

// StepSource provides the steps a wizard runs, in order.
type StepSource interface {
	GetSteps() []*Step
}

// orchestratorStep is the internal interface used by the Wizard.
// Both the provided Step struct and any custom implementation can satisfy this.
type orchestratorStep interface {
	Label() string
	DefaultValue(ctx *context.Context) string
	OnInput(input string, ctx *context.Context) (bool, error)
	OnShow(log func(message ...any))
	IsSensitive() bool
	Next(ctx *context.Context) []*Step
}

// Wizard orchestrates the execution of multiple Steps.
type Wizard struct {
	log           func(message ...any)
	hasRealLogger bool

	// Orchestration state
	ctx              *context.Context
	steps            []orchestratorStep
	currentStepIdx   int
	lastShownStepIdx int

	// TUI state
	name           string // the handler name: the key a remote TUI sends the typed value with, unique per wizard
	label          string
	currentValue   string
	waitingForUser bool

	onComplete func(ctx *context.Context)
	sources    []StepSource
}

// New creates a wizard named name from items that provide steps. The name is the key the daemon dispatches a remote
// TUI's typed value with: give each wizard of a tab its own, e.g. "DeploySecrets".
func New(name string, onComplete func(ctx *context.Context), sources ...StepSource) *Wizard {
	var iSteps []orchestratorStep

	for _, source := range sources {
		for _, s := range source.GetSteps() {
			iSteps = append(iSteps, s)
		}
	}

	w := &Wizard{
		log:              func(...any) {},
		ctx:              context.Background(),
		steps:            iSteps,
		currentStepIdx:   0,
		lastShownStepIdx: -1,
		onComplete:       onComplete,
		name:             name,
		sources:          sources,
	}
	// Initializing step 0 does NOT trigger OnShow automatically because
	// the TUI logger hasn't been injected yet. OnTabActive will trigger it.
	w.initCurrentStep()
	return w
}

func (w *Wizard) initCurrentStep() {
	if w.currentStepIdx >= len(w.steps) {
		w.waitingForUser = false
		if w.onComplete != nil {
			w.onComplete(w.ctx)
			w.onComplete = nil
		}
		return
	}

	step := w.steps[w.currentStepIdx]
	w.label = step.Label()
	w.currentValue = step.DefaultValue(w.ctx)
	w.waitingForUser = true

	// Trigger the step's specific display logic with the screen logger
	w.showCurrentStep()
}

// showCurrentStep safely triggers OnShow exactly once per Step preventing duplicates
// when DevTUI double-fires OnTabActive or when the user manually switches tabs back and forth.
func (w *Wizard) showCurrentStep() {
	if w.currentStepIdx < len(w.steps) && w.lastShownStepIdx != w.currentStepIdx && w.hasRealLogger {
		w.steps[w.currentStepIdx].OnShow(w.log)
		w.lastShownStepIdx = w.currentStepIdx
	}
}
