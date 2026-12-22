package comps

import (
	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/permission"
)

// ConcernDoNotDisturbInert is raised, in debug builds only, when a
// DoNotDisturbSettings has no OnChange: the switch and the choices take a tap
// and nothing moves.
const ConcernDoNotDisturbInert = "do-not-disturb-inert"

// DoNotDisturbSettings edits a core.DoNotDisturb: a switch, and while it is on,
// Vibrate or Silent for each of the two contact groups.
//
//	comps.DoNotDisturbSettings{
//	    Value:    quiet.Get(),
//	    OnChange: quiet.Set,
//	    Access:   hooks.UsePermissionLive(ctx, permission.DoNotDisturb),
//	}
//
//	┌ Column ──────────────────────────────────────────┐
//	│  Do Not Disturb                          ( ●──)  │  SwitchRow
//	│  Starred contacts vibrate, others are silent     │
//	│                                                  │  ─┐
//	│  Priority                 [ Vibrate ][ Silent ]  │   │
//	│  Starred contacts                                │   │ while On
//	│  Others                   [ Vibrate ][ Silent ]  │   │
//	│  Everyone else                                   │  ─┘
//	│  This app needs access to …   [Allow in Settings]│  while On and refused
//	└──────────────────────────────────────────────────┘
//
// comps.Timer draws one for the timer's own setting. It stands alone for an app
// that holds calls for some other reason and calls core.SetDoNotDisturb itself.
//
// # It edits a value and turns nothing on
//
// The widget is controlled and has no hooks, so it may be rendered
// conditionally. What it draws is what the app asked for; hooks.UseTimer or
// core.SetDoNotDisturb is what tells the phone.
//
// # One choice can move the other
//
// Priority contacts are never quieter than everyone else, because the platform
// has no such setting (core/donotdisturb.go). So choosing Vibrate for Others
// moves Priority to Vibrate, and choosing Silent for Priority moves Others to
// Silent. OnChange receives both at once, and the rows always show what the
// phone will do.
//
// # Access
//
// Android lets an app do this only after the user allows it on a Settings
// page. Pass permission.DoNotDisturb's status and the widget says what is
// missing: a refusal adds a line and a button that opens the page, and a
// platform with no such capability (iOS, browsers) draws the switch disabled
// with the reason under it. Left at its zero value, no claim is made.
//
// # Accessibility
//
// The switch is SwitchRow's, named by the title with the summary as its hint.
// Each choice is a toggle button named with its group ("Priority,
// Vibrate"), since "Vibrate" alone is said twice on this screen.
//
// # Theme roles read
//
//	Rows       SwitchRow's and ListRow's: Typography.Body and Caption
//	Choices    Chip's
//	Refusal    Typography.Caption, Colors.TextSecondary
//	Gaps       Spacing.SM
type DoNotDisturbSettings struct {
	// Value is the setting shown.
	Value core.DoNotDisturb

	// OnChange receives the whole new setting on every change.
	OnChange func(core.DoNotDisturb)

	// Access is permission.DoNotDisturb's status; see "Access".
	Access permission.Status

	// OnRequestAccess is called by the button shown when access is refused.
	// Nil asks with permission.Request, which opens the Settings page.
	OnRequestAccess func()

	// Style is applied to the outer column after its defaults.
	Style []core.StyleProp
}

func (d DoNotDisturbSettings) Render(ctx *core.Context) *core.Node {
	t := ctx.Theme()
	if core.IsDebugMode() && d.OnChange == nil {
		core.ReportConcern(ConcernDoNotDisturbInert,
			"DoNotDisturbSettings has no OnChange, so its switch and choices report to nobody and can never move")
	}

	// Normalized for display, so an app's unset or contradictory value is
	// drawn as what the phone would make of it.
	v := d.Value.Normalize()
	unavailable := d.Access == permission.Unavailable

	items := make([]core.PropsAndChildren, 0, len(d.Style)+6)
	items = append(items,
		core.Padding(0),
		core.Gap(float64(t.Spacing.SM)),
		core.Width("100%"),
	)
	items = append(items, asProps(d.Style)...)
	items = append(items, core.Keyed("switch", SwitchRow{
		Title:    "Do Not Disturb",
		Subtitle: d.summary(v, unavailable),
		// A setting carried over from a phone that has it must not read as on
		// here, where it can do nothing.
		On:       v.On && !unavailable,
		Disabled: unavailable,
		OnToggle: func(on bool) {
			next := v
			next.On = on
			d.change(next)
		},
	}))
	if v.On && !unavailable {
		items = append(items,
			core.Keyed("priority", d.group("Priority", "Starred contacts", v.Priority,
				func(a core.DoNotDisturbAlert) { d.change(v.WithPriority(a)) })),
			core.Keyed("others", d.group("Others", "Everyone else", v.Others,
				func(a core.DoNotDisturbAlert) { d.change(v.WithOthers(a)) })),
		)
		// Prompt is not an answer Android gives today, but it means the same
		// thing here: not allowed yet, and asking is worth doing.
		if d.Access == permission.Denied || d.Access == permission.Prompt {
			items = append(items, core.Keyed("access", d.accessRow(t)))
		}
	}
	return core.Column(items...).Render(ctx)
}

// summary is the line under the switch: what is wrong, what it would do, or
// what it is doing.
func (d DoNotDisturbSettings) summary(v core.DoNotDisturb, unavailable bool) string {
	switch {
	case unavailable:
		return "This device doesn't let apps turn it on"
	case !v.On:
		return "Hold calls and notifications"
	case v.Others == core.DoNotDisturbVibrate:
		return "Calls and messages vibrate, all else is silent"
	case v.Priority == core.DoNotDisturbVibrate:
		return "Starred contacts vibrate, others are silent"
	}
	return "Everyone is silent"
}

// alertChoices is the order the two answers are drawn in, and their captions.
var alertChoices = []struct {
	alert core.DoNotDisturbAlert
	label string
}{
	{core.DoNotDisturbVibrate, "Vibrate"},
	{core.DoNotDisturbSilent, "Silent"},
}

// group is one contact group's row.
func (d DoNotDisturbSettings) group(title, who string, now core.DoNotDisturbAlert, choose func(core.DoNotDisturbAlert)) core.View {
	labels := make([]string, len(alertChoices))
	selected := -1
	for i, c := range alertChoices {
		labels[i] = c.label
		if c.alert == now {
			selected = i
		}
	}
	return ListRow{
		Title:    title,
		Subtitle: who,
		Trailing: SegmentedControl{
			Labels:   labels,
			Selected: selected,
			OnSelect: func(i int) {
				if alertChoices[i].alert != now {
					choose(alertChoices[i].alert)
				}
			},
			SegmentLabel: func(label string, _ int) string { return title + ", " + label },
			// The theme insets a Row for use as a screen band, and this one is
			// already inside a row. Pinned, because the text beside it would
			// otherwise squeeze the choices on a narrow phone.
			Style: []core.StyleProp{core.Padding(0), core.FlexShrink(0)},
		},
	}
}

// accessRow says why the setting is not taking effect, and offers the way out.
func (d DoNotDisturbSettings) accessRow(t *core.Theme) core.View {
	ask := d.OnRequestAccess
	if ask == nil {
		ask = func() { permission.Request(permission.DoNotDisturb) }
	}
	return core.Column(
		core.Padding(0),
		core.Gap(float64(t.Spacing.SM)),
		core.Text("This app needs Do Not Disturb access before it can do this.",
			core.UseStyle(t.Typography.Caption),
			core.TextColor(t.Colors.TextSecondary),
		),
		Button{Label: "Allow in Settings", OnTap: ask, Emphasis: EmphasisOutlined},
	)
}

// change reports a new setting, normalized so the app never stores a pair the
// phone would not honour.
func (d DoNotDisturbSettings) change(v core.DoNotDisturb) {
	if d.OnChange != nil {
		d.OnChange(v.Normalize())
	}
}
