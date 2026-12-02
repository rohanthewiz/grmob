// Command gen emits a bridge transcript for the Swift data-layer conformance
// harness (see run.sh). It replays the exact call sequence the iOS shell
// makes — RenderInitial, SetListener, Trigger* per event — against the demo
// app, recording every patch batch in arrival order (synchronous trigger
// returns and asynchronous listener pushes land in one list, exactly as they
// reach the shell's main queue), then snapshots the final full tree. The
// Swift harness mounts the initial tree, applies the batches, and must arrive
// at that same final tree. The recording is internal/transcriptfixture,
// which android/verify replays too.
//
// The recording only ever updates props and styles (the demo app switches tabs
// by props), so the file also carries the fixture's structural transcript:
// reconcile.Diff between hand-built trees, whose steps add, remove and replace
// nodes, the root included, with Go's tree after each one. main.swift replays
// it through the same TreeStore and compares at every step (N-159).
//
// This is the iOS analog of examples/mobileapp/app_test.go: it proves the
// Swift TreeStore/parser agree with the Go reconciler without needing Xcode
// or a simulator.
//
// The file carries one thing besides the transcript: a table of picker option
// lists with the menu core.SelectMenuSections says each decomposes into. It
// rides along here because the harness is a single executable. The table
// itself is internal/menufixture, shared with android/verify and wasm/verify
// — three transliterations of one rule, held to one statement of it.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/rohanthewiz/grmob/internal/bandfixture"
	"github.com/rohanthewiz/grmob/internal/canvasfixture"
	"github.com/rohanthewiz/grmob/internal/menufixture"
	"github.com/rohanthewiz/grmob/internal/pinfixture"
	"github.com/rohanthewiz/grmob/internal/rebasefixture"
	"github.com/rohanthewiz/grmob/internal/transcriptfixture"
)

type transcript struct {
	Initial string   `json:"initial"`
	Steps   []string `json:"steps"`
	Final   string   `json:"final"`

	// The structural transcript (transcriptfixture.Structural), nested rather
	// than flattened beside the recording because it is a second replay with
	// the same shape plus one field, and main.swift decodes both halves of it
	// the same way. See structuralTranscript.
	Structural structuralTranscript `json:"structural"`

	// The picker-menu cases, which have nothing to do with the replay above
	// and ride along in the same file because the harness is one executable.
	// See internal/menufixture.
	MenuCases []menufixture.Case `json:"menuCases"`

	// The text-edit rebase cases: how a focused field replays typing Go has
	// not seen onto Go's rewrite. rebase.swift runs GrMobTextEdits.swift's
	// copy of the rule against internal/rebasefixture's answers.
	RebaseCases []rebasefixture.Case `json:"rebaseCases"`
	// The caret-carry cases: where a focused plain field's caret goes when
	// Go's text is written into it (rebasefixture.Carry). rebase.swift runs
	// GrMobTextEdits.swift's carryPlan, which the field's write uses.
	CarryCases []rebasefixture.CarryCase `json:"carryCases"`

	// The band cases, riding along for the same reason and with even less to
	// do with the replay: they are pure geometry, solved by band.swift through
	// GrMobFlexSolver without any of the runtime being involved. See
	// internal/bandfixture for what they claim and why this renderer is the
	// one being asked.
	BandCases []bandfixture.Case `json:"bandCases"`

	// The pinned-Row cases, the third piece of geometry riding in this file.
	// Each carries a Row, a core.FlexShrink(0) somewhere in it, and the answer
	// a Compose Row gives — so pin.swift can solve the same Row through
	// GrMobFlexSolver and compare the two targets on one fixture. See
	// internal/pinfixture, which is also where the Compose column comes from
	// and where the honest limits of it are written down.
	PinCases []pinfixture.Case `json:"pinCases"`

	// The canvas geometry cases: a viewBox, a box and one path's opcodes,
	// with the mapping core.CanvasMapping gives and the drawing calls the
	// opcodes decode into. canvas.swift runs GrMobCanvasGeometry.swift
	// against them. See internal/canvasfixture.
	CanvasCases []canvasCase `json:"canvasCases"`

	// The canvas text placement cases: a canvas, a CanvasText's wire props
	// and its measured width, with the left edge and place
	// core.CanvasTextPlacement gives. canvas.swift runs
	// grMobCanvasTextPlace against them. See internal/canvasfixture.
	CanvasTextCases []canvasTextCase `json:"canvasTextCases"`

	// Bundled widgets and the VoiceOver shape each labelled container in
	// them takes (childmode.go, N-078).
	ChildModeCases []childModeCase `json:"childModeCases"`
}

// structuralTranscript is transcriptfixture.Structural's transcript in the
// JSON shape main.swift decodes.
//
// After carries the tree Go holds after each step, one per step. The replay
// compares against it at every step rather than only at Final, because the
// sequence ends by replacing the root: a final-only comparison would let that
// replace wipe out any earlier step's misapplied patch before anything looked.
type structuralTranscript struct {
	Initial string   `json:"initial"`
	Steps   []string `json:"steps"`
	After   []string `json:"after"`
	Final   string   `json:"final"`
}

// canvasCase is internal/canvasfixture's case and its answer, flattened into
// the JSON shape canvas.swift decodes. Calls cross as an op letter and its
// operands so the Swift side can compare without a Decodable enum.
type canvasCase struct {
	Name    string      `json:"name"`
	VW      float64     `json:"vw"`
	VH      float64     `json:"vh"`
	BoxW    float64     `json:"boxW"`
	BoxH    float64     `json:"boxH"`
	Stretch bool        `json:"stretch"`
	Mirror  bool        `json:"mirror"`
	Ops     []float64   `json:"ops"`
	SX      float64     `json:"sx"`
	SY      float64     `json:"sy"`
	OX      float64     `json:"ox"`
	OY      float64     `json:"oy"`
	Calls   []canvasOne `json:"calls"`
}

type canvasOne struct {
	Op   string    `json:"op"`
	Args []float64 `json:"args"`
}

func canvasCases() []canvasCase {
	var out []canvasCase
	for _, c := range canvasfixture.Cases() {
		w := canvasfixture.WantFor(c)
		cc := canvasCase{Name: c.Name, VW: c.VW, VH: c.VH, BoxW: c.BoxW, BoxH: c.BoxH,
			Stretch: c.Stretch, Mirror: c.Mirror, Ops: c.Ops, SX: w.SX, SY: w.SY, OX: w.OX, OY: w.OY}
		for _, call := range w.Calls {
			args := call.Args
			if args == nil {
				args = []float64{}
			}
			cc.Calls = append(cc.Calls, canvasOne{call.Op, args})
		}
		out = append(out, cc)
	}
	return out
}

// canvasTextCase is internal/canvasfixture's text case and its answer. The
// props cross as a JSON document of their own, which canvas.swift reads with
// JSONSerialization. A Decodable struct cannot hold a [String: Any], and
// JSONSerialization is how the runtime's props reach the renderer, so the
// Swift side sees NSNumbers where the app does.
type canvasTextCase struct {
	Name     string  `json:"name"`
	VW       float64 `json:"vw"`
	VH       float64 `json:"vh"`
	BoxW     float64 `json:"boxW"`
	BoxH     float64 `json:"boxH"`
	Stretch  bool    `json:"stretch"`
	Mirror   bool    `json:"mirror"`
	Props    string  `json:"props"`
	Width    float64 `json:"width"`
	Left     float64 `json:"left"`
	Fallback bool    `json:"fallback"`
}

func canvasTextCases() []canvasTextCase {
	var out []canvasTextCase
	for _, c := range canvasfixture.TextCases() {
		w := canvasfixture.TextWantFor(c)
		props, err := json.Marshal(canvasfixture.TextProps(c))
		if err != nil {
			fatal("canvas text case %q: %v", c.Name, err)
		}
		out = append(out, canvasTextCase{Name: c.Name, VW: c.VW, VH: c.VH, BoxW: c.BoxW, BoxH: c.BoxH,
			Stretch: c.Stretch, Mirror: c.Mirror, Props: string(props), Width: c.Width,
			Left: w.Left, Fallback: w.Fallback})
	}
	return out
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func main() {
	// The bridge replay, shared with android/verify (internal/transcriptfixture).
	tr, err := transcriptfixture.Record()
	if err != nil {
		fatal("record the transcript: %v", err)
	}
	// And the shape-changing patches the recording never produces, shared
	// with android/verify too (replay.go).
	st, err := transcriptfixture.Structural()
	if err != nil {
		fatal("build the structural transcript: %v", err)
	}
	// One tree per step is the whole point of After; a fixture that stopped
	// giving them would leave the per-step comparison silently comparing
	// nothing, so the side that owns the trees refuses to write that.
	if len(st.After) != len(st.Steps) {
		fatal("the structural transcript has %d trees for %d steps; it must give one per step",
			len(st.After), len(st.Steps))
	}

	// The pin fixture states what would make it vacuous, and it is asked here
	// rather than in the Swift harness: a Row that does not overflow squeezes
	// nobody, a pinned child in it is indistinguishable from an unpinned one,
	// and both targets would go on agreeing about nothing. Refusing to WRITE
	// such a transcript is stronger than refusing to read one, because it is
	// the side that owns the numbers.
	if err := pinfixture.Validate(); err != nil {
		fatal("the pinned-Row fixture is vacuous: %v", err)
	}

	out, err := json.Marshal(transcript{
		Initial: tr.Initial, Steps: tr.Steps, Final: tr.Final,
		Structural: structuralTranscript{
			Initial: st.Initial, Steps: st.Steps, After: st.After, Final: st.Final,
		},
		MenuCases:   menufixture.Cases(),
		RebaseCases: rebasefixture.Cases(),
		CarryCases:  rebasefixture.CarryCases(),
		BandCases:   bandfixture.Cases(),
		PinCases:    pinfixture.Cases(),

		CanvasCases:     canvasCases(),
		CanvasTextCases: canvasTextCases(),

		ChildModeCases: childModeCases(),
	})
	if err != nil {
		fatal("marshal transcript: %v", err)
	}
	os.Stdout.Write(out)
}
