# Package comps — Data display & maps

```go
import "github.com/rohanthewiz/grmob/comps"
```

Avatars and avatar stacks, stat tiles, stock tickers, the compass, clocks, countdowns, alarms, timers and Do Not Disturb settings, an audio player, an immersive picture gallery, message bubbles and threads, typing indicators, reaction bars, polls, threaded discussions, expandable text, Bible verses and verse-by-verse Bible study, QR codes, map panels and static maps.

One of 8 topic pages of [package comps](comps.md), which has the package overview and an index of every topic. This page documents the declarations in `comps/avatar.go`, `comps/avatar_stack.go`, `comps/stat_tile.go`, `comps/stock_ticker.go`, `comps/compass.go`, `comps/clock.go`, `comps/timers.go`, `comps/alarm.go`, `comps/timer.go`, `comps/do_not_disturb.go`, `comps/audio_player.go`, `comps/gallery.go`, `comps/message_bubble.go`, `comps/message_thread.go`, `comps/typing_indicator.go`, `comps/reaction_bar.go`, `comps/poll.go`, `comps/expandable_text.go`, `comps/qr_code.go`, `comps/map_panel.go`, `comps/static_map.go`, `comps/bible_verse.go`, `comps/bible_study.go`, `comps/discussion.go`.

## Index

- [Constants](#constants) — `ConcernAudioPlayerNoTrack`, `ConcernBibleStudyInert`, `ConcernBibleStudyNoVerses`, `ConcernBibleVerseEmpty`, `ConcernCountdownUntilUnset`, `ConcernDiscussionReplyTargetMissing`, `ConcernDoNotDisturbInert`, `ConcernGalleryFrozen`, `ConcernNoMapProvider`, `ConcernPollInert`, `ConcernQRDataTooLong`, `ConcernReactionBarInert`, and 15 more
- [`func FitRegion`](#func-fitregion)
- [`func GoogleMapsHandoff`](#func-googlemapshandoff)
- [`func OSMStaticMap`](#func-osmstaticmap)
- [`func OpenStreetMapHandoff`](#func-openstreetmaphandoff)
- [`func PlaceCount`](#func-placecount)
- [`type AlarmRinging`](#type-alarmringing)
    - [`func (AlarmRinging) Render`](#func-alarmringing-render)
- [`type AlarmRow`](#type-alarmrow)
    - [`func (AlarmRow) Render`](#func-alarmrow-render)
- [`type AnalogClock`](#type-analogclock)
    - [`func (AnalogClock) Render`](#func-analogclock-render)
- [`type AudioPlayer`](#type-audioplayer)
    - [`func (AudioPlayer) Render`](#func-audioplayer-render)
- [`type Avatar`](#type-avatar)
    - [`func (Avatar) Render`](#func-avatar-render)
- [`type AvatarStack`](#type-avatarstack)
    - [`func (AvatarStack) Render`](#func-avatarstack-render)
- [`type BibleStudy`](#type-biblestudy)
    - [`func (BibleStudy) Render`](#func-biblestudy-render)
- [`type BibleStudyTool`](#type-biblestudytool)
    - [`func DefaultBibleStudyTools`](#func-defaultbiblestudytools)
- [`type BibleVerse`](#type-bibleverse)
    - [`func (BibleVerse) Render`](#func-bibleverse-render)
- [`type BibleVerseLine`](#type-bibleverseline)
- [`type Compass`](#type-compass)
    - [`func (Compass) Render`](#func-compass-render)
- [`type Countdown`](#type-countdown)
    - [`func (Countdown) Render`](#func-countdown-render)
- [`type DigitalClock`](#type-digitalclock)
    - [`func (DigitalClock) Render`](#func-digitalclock-render)
- [`type Discussion`](#type-discussion)
    - [`func (Discussion) Render`](#func-discussion-render)
- [`type DiscussionComment`](#type-discussioncomment)
- [`type DoNotDisturbSettings`](#type-donotdisturbsettings)
    - [`func (DoNotDisturbSettings) Render`](#func-donotdisturbsettings-render)
- [`type ECLevel`](#type-eclevel)
- [`type ExpandableText`](#type-expandabletext)
    - [`func (ExpandableText) Render`](#func-expandabletext-render)
- [`type Gallery`](#type-gallery)
    - [`func (Gallery) Render`](#func-gallery-render)
- [`type GalleryFlip`](#type-galleryflip)
- [`type GalleryIndicator`](#type-galleryindicator)
- [`type GalleryItem`](#type-galleryitem)
- [`type GalleryLabels`](#type-gallerylabels)
- [`type GalleryLook`](#type-gallerylook)
- [`type GalleryMotion`](#type-gallerymotion)
- [`type GalleryState`](#type-gallerystate)
- [`type GalleryTransition`](#type-gallerytransition)
- [`type GalleryZoom`](#type-galleryzoom)
- [`type MapHandoff`](#type-maphandoff)
- [`type MapPanel`](#type-mappanel)
    - [`func (MapPanel) Render`](#func-mappanel-render)
- [`type MapPin`](#type-mappin)
- [`type MessageBubble`](#type-messagebubble)
    - [`func (MessageBubble) Render`](#func-messagebubble-render)
- [`type MessageThread`](#type-messagethread)
    - [`func (MessageThread) Render`](#func-messagethread-render)
- [`type Poll`](#type-poll)
    - [`func (Poll) Render`](#func-poll-render)
- [`type PollOption`](#type-polloption)
- [`type QRCode`](#type-qrcode)
    - [`func (QRCode) Render`](#func-qrcode-render)
- [`type Reaction`](#type-reaction)
- [`type ReactionBar`](#type-reactionbar)
    - [`func (ReactionBar) Render`](#func-reactionbar-render)
- [`type StatTile`](#type-stattile)
    - [`func (StatTile) Render`](#func-stattile-render)
- [`type StaticMap`](#type-staticmap)
    - [`func (StaticMap) Area`](#func-staticmap-area)
    - [`func (StaticMap) Render`](#func-staticmap-render)
- [`type StaticMapArea`](#type-staticmaparea)
- [`type StaticMapProvider`](#type-staticmapprovider)
    - [`func GoogleStaticMap`](#func-googlestaticmap)
- [`type StockQuote`](#type-stockquote)
- [`type StockTicker`](#type-stockticker)
    - [`func (StockTicker) Render`](#func-stockticker-render)
- [`type Stopwatch`](#type-stopwatch)
    - [`func (Stopwatch) Render`](#func-stopwatch-render)
- [`type ThreadMessage`](#type-threadmessage)
- [`type Timer`](#type-timer)
    - [`func (Timer) Render`](#func-timer-render)
- [`type TimerRinging`](#type-timerringing)
    - [`func (TimerRinging) Render`](#func-timerringing-render)
- [`type TypingIndicator`](#type-typingindicator)
    - [`func (TypingIndicator) Render`](#func-typingindicator-render)

## Constants

```go
const (
	// DefaultMapPanelHeight is a map tall enough to have a shape and short
	// enough to leave a caption and a row or two of context on a phone screen.
	DefaultMapPanelHeight = "280px"

	// MinFitSpread is the tightest view FitRegion will open at, in degrees of
	// latitude — about 550 metres, which is a few blocks.
	//
	// It exists because a single pin has a spread of zero and the logarithm of
	// a division by zero is not a zoom level. A floor rather than a branch:
	// one rule, no arm that runs only for one point, and the floor is the view
	// a single pin wants anyway.
	MinFitSpread = 0.005

	// FitPadding widens the fitted span so the outermost pins are not against
	// the edge of the frame. A fifth, which is about one pin's height at the
	// sizes a panel is drawn at.
	FitPadding = 1.2

	// MinFitZoom and MaxFitZoom bound the answer. 19 is as deep as the
	// standard tile pyramid goes; 1 is a view half the globe wide, which is
	// the widest this returns.
	//
	// Not 0, even though 0 is the world and would fit anything: core.Region
	// reads a zero Zoom as "unstated" and substitutes core.DefaultMapZoom, so
	// returning 0 here would hand back a neighbourhood view of a set spanning
	// continents — the exact opposite of what was asked for. See
	// core.Region.Zoom, which explains why zero cannot mean the world.
	MinFitZoom = 1.0
	MaxFitZoom = 19.0
)
```

<small>[comps/map_panel.go:116](https://github.com/rohanthewiz/grmob/blob/master/comps/map_panel.go#L116)</small>

The defaults and the one clamp, named so a caller can reason about them without reading the render function.

```go
const (
	// DefaultMapZoom is street level: a block or two across the image, which
	// is the scale at which "where is this" is legible. 15 on the slippy
	// scale, the same number both providers mean by it.
	//
	// One level deeper than core.MapView's default, and the gap is the
	// difference between the two widgets: a static map answers "where is this
	// one place", a live map is usually showing a set, and one level out is
	// about four times the area.
	DefaultMapZoom = 15

	// DefaultMapWidth and DefaultMapHeight are a 16:9 panel the width of a
	// phone card. Landscape because a map of one point has nothing to say
	// vertically that it does not say horizontally, and a tall map wastes the
	// screen a caption wants.
	DefaultMapWidth  = 320
	DefaultMapHeight = 180

	// MaxMapDimension is the smaller of the two bundled providers' limits.
	// Google's free static API refuses above 640 per side; the OSM service's
	// ceiling is the same order. See StaticMap.Width for why this clamps
	// rather than passing the request through to be refused.
	MaxMapDimension = 640

	// DefaultMapScale is one image pixel per logical pixel, which is what a
	// caller who says nothing about the device gets — and what every caller
	// got before Scale existed. See "Device pixel ratio" on StaticMap for why
	// it is not read off the screen.
	DefaultMapScale = 1

	// MaxMapScale is 3, the deepest ratio shipping phones use. It clamps the
	// *request*, and is not a promise about the answer: Google's API tops out
	// at MaxGoogleMapScale and a provider with no scale of its own serves 1x
	// whatever it is handed.
	MaxMapScale = 3

	// MaxGoogleMapScale is what the Maps Static API accepts — 1 or 2, and
	// nothing else. A 3x device therefore gets the 2x image, which is the
	// sharpest thing that API will serve and still four times the pixels of
	// the 1x it used to get.
	//
	// Google applies its size limit *before* scaling, which is why Width and
	// Height are not also divided down to make room: a scale=2 request for a
	// 640px box is accepted and served as 1280px.
	MaxGoogleMapScale = 2

	// MercatorLatLimit is where Web Mercator stops. Every tile provider here
	// projects with it, so this is the edge of the addressable world rather
	// than a choice — see StaticMap.Lat.
	MercatorLatLimit = 85.0511
)
```

<small>[comps/static_map.go:253](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L253)</small>

ConcernAudioPlayerNoTrack is raised, in debug builds only, when an AudioPlayer has no Track.URL. Play would load nothing, so the widget disables it — and a player whose only button is dimmed looks exactly like one waiting for its stream to buffer.

```go
const ConcernAudioPlayerNoTrack = "audio-player-no-track"
```

<small>[comps/audio_player.go:15](https://github.com/rohanthewiz/grmob/blob/master/comps/audio_player.go#L15)</small>

ConcernBibleStudyInert is raised, in debug builds only, when a BibleStudy has neither StudyURL nor OnStudy. Its verses would then lead nowhere, so it draws a plain BibleVerse instead of rows that look tappable and are not.

```go
const ConcernBibleStudyInert = "bible-study-inert"
```

<small>[comps/bible_study.go:13](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_study.go#L13)</small>

ConcernBibleStudyNoVerses is raised, in debug builds only, when a BibleStudy's passage has Text but no Verses. A single run of text has no verse to study, so it draws as a plain BibleVerse.

```go
const ConcernBibleStudyNoVerses = "bible-study-no-verses"
```

<small>[comps/bible_study.go:18](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_study.go#L18)</small>

ConcernBibleVerseEmpty is raised, in debug builds only, when a BibleVerse has no text, no verses, no error and is not Loading. It draws a card with a reference and nothing quoted under it, which reads as a failed load that nobody reported.

```go
const ConcernBibleVerseEmpty = "bible-verse-empty"
```

<small>[comps/bible_verse.go:13](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_verse.go#L13)</small>

ConcernCountdownUntilUnset is raised, in debug builds only, when Until is the zero time.Time. The countdown is then permanently expired: it draws 0:00 and fires OnDone on its first pass, which on screen is exactly what a timer that has just finished looks like. So a Countdown rendered before its deadline was assigned — a struct built from a half-filled record, a field spelled differently in the caller — would otherwise announce itself as a completed timer and nobody would go looking.

```go
const ConcernCountdownUntilUnset = "countdown-until-unset"
```

<small>[comps/timers.go:20](https://github.com/rohanthewiz/grmob/blob/master/comps/timers.go#L20)</small>

ConcernDiscussionReplyTargetMissing is raised, in debug builds only, when Discussion.ReplyingTo names a key no comment has. The composer is drawn at the top instead, so the reader's draft does not vanish, but it is no longer under the comment the app thinks it is answering.

```go
const ConcernDiscussionReplyTargetMissing = "discussion-reply-target-missing"
```

<small>[comps/discussion.go:13](https://github.com/rohanthewiz/grmob/blob/master/comps/discussion.go#L13)</small>

ConcernDoNotDisturbInert is raised, in debug builds only, when a DoNotDisturbSettings has no OnChange: the switch and the choices take a tap and nothing moves.

```go
const ConcernDoNotDisturbInert = "do-not-disturb-inert"
```

<small>[comps/do_not_disturb.go:11](https://github.com/rohanthewiz/grmob/blob/master/comps/do_not_disturb.go#L11)</small>

ConcernGalleryFrozen is raised, in debug builds only, when a Gallery is Controlled but has no OnChange. Every control then asks for a change that nobody makes, so the arrows, the dots, the flip and the zoom all look live and do nothing.

```go
const ConcernGalleryFrozen = "gallery-frozen"
```

<small>[comps/gallery.go:15](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L15)</small>

ConcernNoMapProvider: a StaticMap rendered with no Provider, which draws an empty frame. It is a development-time finding rather than a panic because the failure is survivable — a screen missing its map is still a screen — and because the fix is configuration, which is exactly the class of mistake that is invisible in a running app and obvious in a concern list.

```go
const ConcernNoMapProvider = "no-map-provider"
```

<small>[comps/static_map.go:336](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L336)</small>

ConcernPollInert is raised, in debug builds only, when a Poll is still asking — no option is Mine and ShowResults is off — and has no OnVote. It draws buttons that record nothing.

```go
const ConcernPollInert = "poll-inert"
```

<small>[comps/poll.go:13](https://github.com/rohanthewiz/grmob/blob/master/comps/poll.go#L13)</small>

ConcernQRDataTooLong is raised, in debug builds only, when Data is longer than any QR Code can hold at the requested level. The widget then draws nothing: there is no half of a QR Code that is worth showing, and a symbol that encodes a truncated URL is worse than a blank space because it scans.

```go
const ConcernQRDataTooLong = "qr-data-too-long"
```

<small>[comps/qr_code.go:54](https://github.com/rohanthewiz/grmob/blob/master/comps/qr_code.go#L54)</small>

ConcernReactionBarInert is raised, in debug builds only, when a ReactionBar that is not Disabled has no OnToggle. Its chips look tappable and do nothing, which is the one silent way to get this widget wrong.

```go
const ConcernReactionBarInert = "reaction-bar-inert"
```

<small>[comps/reaction_bar.go:12](https://github.com/rohanthewiz/grmob/blob/master/comps/reaction_bar.go#L12)</small>

ConcernStopwatchSinceUnset is raised, in debug builds only, when Running is true and Since is the zero time.Time. The elapsed time is then measured from year 1, which reads as a seventeen-million-hour stopwatch — visibly wrong, but only if somebody is looking at the digits rather than at a screenshot, and silently wrong in the accessible label.

```go
const ConcernStopwatchSinceUnset = "stopwatch-since-unset"
```

<small>[comps/timers.go:27](https://github.com/rohanthewiz/grmob/blob/master/comps/timers.go#L27)</small>

ConcernTimerInert is raised, in debug builds only, when a Timer has no OnChange. Start is then a button that does nothing, and every other control with it.

```go
const ConcernTimerInert = "timer-inert"
```

<small>[comps/timer.go:17](https://github.com/rohanthewiz/grmob/blob/master/comps/timer.go#L17)</small>

## Functions

### func FitRegion

```go
func FitRegion(pins []MapPin) (core.Region, bool)
```

FitRegion is the view that contains every pin: a centre and the zoom level at which the whole set is on screen.

Exported separately from the widget because it is the reusable half. A caller driving core.MapView directly — holding the region in state, echoing OnRegionChange — still needs this answer for its opening view, and the alternative is every such caller deriving the same logarithm.

	zoom ≈ log2(360 / spread in degrees)

#### The projection correction

The longitude spread is scaled by the cosine of the centre latitude before the two spans are compared. A degree of longitude narrows towards the poles and a degree of latitude does not, so a fit computed from raw degrees is too tight in Reykjavík and about right in Quito. Whichever span needs the wider view decides.

Very near a pole the cosine approaches zero and the correction stops being meaningful, so it is floored — a map that far north is showing one place anyway.

#### Two sets it does not fit, and says so here rather than pretending

A set spanning more than half the globe is clamped to MinFitZoom rather than contained: that is a view 180 degrees wide, and the alternative would be a zoom core.Region cannot express (see MinFitZoom). Pins outside it are off screen, and a map of the whole planet would not have shown them usefully anyway.

A set straddling the antimeridian used to be measured the long way round: Tokyo and Honolulu are 62 degrees apart going east and were read as 298 going the other way, so the fit opened on the Atlantic with both pins off the edges. That is fixed, and the fix is longitudeSpan — the smallest arc of longitude containing every point, found as the complement of the widest gap between adjacent points.

The thing that makes it a fix rather than a trade is that the answer does not change for any set that does not straddle. For those, the widest gap IS the one that wraps from the easternmost point back round to the westernmost, so its complement runs from min to max and the centre is the same place the average used to give, arrived at by the general rule.

The same \*place\*, not the same float. The old path added two longitudes and halved; this one adds half a width to an endpoint, which is one subtraction fewer and cancels less. A real set of pins in Austin moved from -97.75800000000001 to -97.758 — fourteen significant figures of agreement, a few nanometres of ground, and a re-recorded snapshot. Worth saying plainly because "nothing moves" is what this paragraph wanted to claim and is not quite what is true.

The centre it returns is the middle of that arc, which is the contract a \*fit\* wants. A circular mean — the direction of the summed unit vectors — is the other candidate and is the wrong one here: it is pulled by clusters, so nineteen pins in Tokyo and one in Honolulu would centre on Tokyo and leave the twentieth off screen, which is precisely what a fit must not do.

#### An empty set has no answer

FitRegion of nothing returns the zero Region and false. There is no sensible centre for no points, and the tempting answer — 0,0 — is a real place in the Gulf of Guinea that a map will happily draw. Same rule as comps.StaticMap's "Zero is a place": a caller with nothing to show must not render the map at all.

<small>[comps/map_panel.go:212](https://github.com/rohanthewiz/grmob/blob/master/comps/map_panel.go#L212)</small>

### func GoogleMapsHandoff

```go
func GoogleMapsHandoff(lat, lng float64, label string) string
```

GoogleMapsHandoff is the default tap target: Google's documented cross-platform maps URL.

It is the one URL all three platforms resolve, and on both phones it reaches the installed maps app rather than a browser tab — which is the whole point of handing off at all.

The label is deliberately not in it, and the reason is worth stating because the URL has a slot that looks like it wants one. \`query\` is a \*search\*: given a name it runs a geocode, which for "St Mary's" lands on whichever St Mary's the search liked, possibly in another country. Given a coordinate pair it lands on the coordinate. The app knows exactly where this place is, so it says so, and the pin is unnamed rather than wrong.

A caller who wants the name \*and\* the point has to pick a platform to say it to — \`geo:lat,lng?q=lat,lng(Label)\` on Android, \`[https://maps.apple.com/?ll=lat,lng&q=Label](https://maps.apple.com/?ll=lat,lng&q=Label)\` on iOS — which is what the label parameter on this signature is for.

<small>[comps/static_map.go:440](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L440)</small>

### func OSMStaticMap

```go
func OSMStaticMap(a StaticMapArea) string
```

OSMStaticMap renders through staticmap.openstreetmap.de, the OpenStreetMap community's static-image service.

Deprecated: that service no longer exists. The OpenStreetMap wiki's StaticMapLite page says "This service has been discontinued", and the host stopped resolving — NXDOMAIN, checked 2026-09-11. Every URL this function builds is now a fetch that fails and a frame that stays empty.

It is kept rather than deleted for two reasons. A caller that names it still compiles, which is the difference between a deprecation and a breakage; and a provider that returns a URL to a dead host is a far easier thing to diagnose than a symbol that has gone away, because the URL is printable and the failure is one nslookup from being understood.

It was this package's default, on the strength of being keyless. See "The image is a network fetch, and the provider is required" on StaticMap for what replaced it, which is nothing, and why.

Scale is ignored. The service had no scale parameter while it was up.

The marker style name ("ol-marker") is the service's own vocabulary rather than anything this package defines, which is the general shape of a provider function — it translates a StaticMapArea into one service's dialect and nothing more.

<small>[comps/static_map.go:375](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L375)</small>

### func OpenStreetMapHandoff

```go
func OpenStreetMapHandoff(lat, lng float64, label string) string
```

OpenStreetMapHandoff opens the point on openstreetmap.org, for an app that would rather not send its users to Google.

It opens a browser on every platform, including the two with a maps app installed — OSM has no app with a URL scheme to claim the link. That is the trade, and it is the reason this is not the default: directions are what a person taps a map for, and a browser is a worse place to get them.

<small>[comps/static_map.go:454](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L454)</small>

### func PlaceCount

```go
func PlaceCount(n int) string
```

PlaceCount is the caption a MapPanel usually wants: how many places are on the map, which is not the same number as how many things the caller has.

A recurring event is many entries and one pin; an item with no coordinates is not on the map at all. Saying "3 places" rather than "3 events" is the difference between a caption and a wrong count, and it is a mistake worth one exported function to not make twice.

<small>[comps/map_panel.go:383](https://github.com/rohanthewiz/grmob/blob/master/comps/map_panel.go#L383)</small>

## Types

### type AlarmRinging

```go
type AlarmRinging struct {
	Alarm alarm.Alarm

	// Hour24 writes the time as 06:30.
	Hour24 bool

	OnSnooze  func()
	OnDismiss func()

	// Style is applied last, to the panel.
	Style []core.StyleProp
}
```

AlarmRinging is the screen an alarm puts up while it rings: the time it was set for, its label, and two buttons.

	ringer := hooks.UseAlarms(ctx, alarms.Get(), opts)
	if a, ok := ringer.Ringing(); ok {
	    return comps.AlarmRinging{Alarm: a, OnSnooze: ringer.Snooze, OnDismiss: ringer.Dismiss}
	}

	          ┌───────────────────────┐
	          │        6:30 AM        │   the alarm's time, display size
	          │        Wake up        │   label, if any
	          │                       │
	          │ [       Snooze      ] │   filled: the easy target half-awake
	          │ [      Dismiss      ] │   outlined
	          └───────────────────────┘

#### Why Snooze is the big button

Every alarm clock makes snooze the easy target and dismiss the deliberate one, because the costly mistake is dismissing by accident — a snooze pressed by mistake costs nine minutes, a dismiss pressed by mistake costs the morning. Filled against outlined is that distinction in this library's vocabulary. OnSnooze nil drops the button, for an alarm with no snooze.

#### Accessibility

The panel is an alert (core.RoleAlert), so a screen reader announces it when it appears rather than waiting for the user to find it, and its label is a sentence: "Alarm, 6:30 AM, Wake up". The time and label inside are hidden to avoid reading that twice; the buttons are ordinary buttons.

<small>[comps/alarm.go:76](https://github.com/rohanthewiz/grmob/blob/master/comps/alarm.go#L76)</small>

#### func (AlarmRinging) Render

```go
func (r AlarmRinging) Render(ctx *core.Context) *core.Node
```

<small>[comps/alarm.go:89](https://github.com/rohanthewiz/grmob/blob/master/comps/alarm.go#L89)</small>

### type AlarmRow

```go
type AlarmRow struct {
	Alarm alarm.Alarm

	// Hour24 writes the time as 06:30 rather than 6:30 AM.
	Hour24 bool

	// OnToggle receives the new Enabled value.
	OnToggle func(on bool)

	// Style is passed through to the row.
	Style []core.StyleProp
}
```

AlarmRow is one alarm in a list: its time as the title, its label and repeat days under it, and a switch that turns it on and off.

	core.For(alarms.Get(), func(a alarm.Alarm, i int) core.View {
	    return core.Keyed(a.ID, comps.AlarmRow{Alarm: a, OnToggle: func(on bool) { setEnabled(a.ID, on) }})
	})

It is a SwitchRow, so everything in that type's doc applies — the whole row toggles, and OnToggle is a setter that receives the new value. The subtitle is "Wake up · Weekdays", or just the days for an unlabelled alarm, which is what a reader hears as the switch's hint after hearing the time as its name.

<small>[comps/alarm.go:19](https://github.com/rohanthewiz/grmob/blob/master/comps/alarm.go#L19)</small>

#### func (AlarmRow) Render

```go
func (r AlarmRow) Render(ctx *core.Context) *core.Node
```

<small>[comps/alarm.go:32](https://github.com/rohanthewiz/grmob/blob/master/comps/alarm.go#L32)</small>

### type AnalogClock

```go
type AnalogClock struct {
	// Time is the instant to draw, in the location it should be read in.
	Time time.Time

	// Size is the dial's diameter in px; 0 means 200.
	Size float64

	// ShowSeconds draws the second hand.
	ShowSeconds bool

	// Numerals draws 1–12 inside the ticks.
	Numerals bool

	// MinuteTicks adds a fine tick for every minute between the hour ticks.
	// Off by default: it is 48 more layers, and at small sizes the ticks run
	// together into a ring.
	MinuteTicks bool

	// Smooth animates each step of the hands (a short ease-out) instead of
	// jumping like a quartz movement. See "Angles" above for the midnight
	// caveat that comes with it.
	Smooth bool

	// Face fills the dial and Ink draws the ticks, numerals and the hour and
	// minute hands; empty uses the theme's Surface and TextPrimary.
	// SecondColor draws the second hand and hub, and defaults to Primary so
	// the fastest-moving part is the one the eye can find.
	Face        string
	Ink         string
	SecondColor string

	// Style is applied last, to the stack.
	Style []core.StyleProp

	// AccessibilityLabel overrides the spoken time.
	AccessibilityLabel string
}
```

AnalogClock draws a time as a clock face with hands.

	now := hooks.UseNow(ctx, time.Second)
	comps.AnalogClock{Time: now, ShowSeconds: true, Numerals: true}

#### How a hand pivots at the centre

core.Rotate turns a node about its own centre and deliberately has no transform-origin; its doc says to wrap the thing in a box whose centre is the pivot. So every hand, tick and numeral is its own layer of a ZStack, and each layer is exactly the size of the dial. The layer is what turns, and its centre is the dial's centre:

	┌───────────────┐   one layer, size × size, Rotate(angle)
	│               │
	│   (spacer)    │   height = size/2 − length
	│       ┃       │
	│       ┃       │   the hand: length + tail tall, horizontally centred
	│       ● ──────┼── the layer's centre, which the hand's lower end passes
	│       ┃       │   tail (second hand only)
	│               │
	└───────────────┘

Everything outside the stick is transparent, so a stack of such layers draws as a face with hands. The cost is one node per layer, which on every target is a view with no content, and it uses only primitives that already agree on all four (see Style.Rotate's table) — no shape primitive needed.

#### Angles, and why they do not wrap

All three hands are derived from the seconds elapsed in the local day:

	hour   = s / 120     0 … 720°   (two turns a day)
	minute = s / 10      0 … 8640°
	second = s × 6       0 … 518400°

Unwrapped because Smooth animates each change with a Transition, and a transition from 354° to 0° sweeps the long way back. Rotate passes its value through unnormalised for exactly this reason. The largest value is well within Compose's Float precision (about 0.03° at that magnitude).

The day does roll over. At midnight every hand's angle falls to zero, which under a Transition would spin the second hand backwards 1,440 turns; so the pass whose time is in the first second of the day omits the Transition and the hands jump. A caller that skips that exact second (an app suspended over midnight) sees one backwards sweep, and only with Smooth.

#### Accessibility

One element that says the time, as DigitalClock does; the face is hidden.

<small>[comps/clock.go:216](https://github.com/rohanthewiz/grmob/blob/master/comps/clock.go#L216)</small>

#### func (AnalogClock) Render

```go
func (c AnalogClock) Render(ctx *core.Context) *core.Node
```

<small>[comps/clock.go:271](https://github.com/rohanthewiz/grmob/blob/master/comps/clock.go#L271)</small>

### type AudioPlayer

```go
type AudioPlayer struct {
	// Track is what this player plays. URL is required, and is how the
	// widget recognizes its own track in the shared status.
	Track core.AudioTrack

	// SkipSeconds is the back / forward step; 0 means 15, and a negative
	// value leaves the skip buttons out.
	SkipSeconds float64

	// Rates, when set, adds a speed button that cycles through them in order
	// ("Speed 1.25×"). A rate the player is at that is not in the list steps
	// to the first.
	Rates []float64

	// ShowStop adds a Stop button, which unloads the track.
	ShowStop bool

	// Waveform, when set, draws the track's loudness above the seek bar as a
	// comps.Waveform whose played part follows the position (the scrub
	// reading too, so it fills under the finger). The peaks are the
	// caller's, 0 to 1 in time order; see Waveform for where they come from.
	// It is a picture and not a control (no event carries a tap's x), so the
	// slider stays, and the strip is hidden from screen readers, to whom the
	// slider already speaks the position.
	Waveform []float64

	// Style is applied to the outer column after its defaults.
	Style []core.StyleProp
}
```

AudioPlayer is the transport for one track on the app's one player: the title, a seek bar with the elapsed and total time under it, and back / play-pause / forward, with an optional speed button and Stop.

	comps.AudioPlayer{
	    Track: core.AudioTrack{URL: sermon.URL, Title: sermon.Title, Artist: sermon.Speaker},
	    Rates: []float64{1, 1.25, 1.5, 2},
	}

	┌ Column  role=group  name=Title ──────────────────────┐
	│ Sunday, 14 March                                     │  Typography.Body, bold
	│ Pastor Ade                                           │  Artist, or the state
	│ ╷┃╷┃┃╷╷┃╷╷┃┃╷┃╷╷┃╷┃┃╷╷┃╷                             │  Waveform, when given peaks
	│ ●━━━━━━━━━━━━━━━━○──────────────────────────────     │  Slider, seeks on release
	│ 12:04                                        41:30   │  elapsed · total
	│            [ −15s ]  [ Pause ]  [ +15s ]             │
	│               [ Speed 1.25× ]  [ Stop ]              │  when Rates / ShowStop
	└──────────────────────────────────────────────────────┘

#### One player, many widgets

core's audio is a singleton (see core/audio.go): one stream, one media session, one lock screen. So an AudioPlayer does not own a player, it is a view of the one there is, and it asks one question of the status: is the loaded track mine (same URL)? If it is, the controls drive it. If it is not — nothing loaded, or another screen's track — this widget shows its own track idle, Play loads it (replacing whatever was playing, as a phone does), and the other controls are disabled because they would act on somebody else's stream. A list of sermons can therefore put an AudioPlayer on every detail screen without any of them fighting.

#### The scrub reading is the widget's

While the thumb is down, the elapsed time follows the finger, and the seek happens once, on release (core.OnSliderChangeEnd). The thumb itself needs nothing — the native renderers show the finger's value during a drag — but the time label does, so the widget holds "dragging to t" in a hook.

That is the opposite of SliderRow, which gives its draft to the caller, and the difference is what the reading is for. SliderRow's live reading is decoration on a value the app owns, and holding it would charge every SliderRow a whole-tree render per drag tick. Here the value being drafted is the host's playback position, which no app holds, and the reading is the point of scrubbing: you are looking for 12:04. The cost is also already paid — a playing track re-renders the tree on every status tick.

#### Accessibility

The column is a RoleGroup named by the track's title, so a reader entering it hears what is playing. The seek bar is named "Position" with its value spoken as "12:04 of 41:30" rather than as seconds. The skip buttons show "−15s" and are named "Back 15 seconds" / "Forward 15 seconds".

#### Theme roles read

	Title        Typography.Body, bold
	Second line  Typography.Caption over TextSecondary
	Times        Typography.Caption over TextSecondary
	Controls     comps.Button: Play filled, the rest outlined
	Gaps         Spacing.SM

<small>[comps/audio_player.go:77](https://github.com/rohanthewiz/grmob/blob/master/comps/audio_player.go#L77)</small>

#### func (AudioPlayer) Render

```go
func (p AudioPlayer) Render(ctx *core.Context) *core.Node
```

Render draws the transport. It takes two hook slots — the audio status subscription and the scrub reading — so render it unconditionally.

<small>[comps/audio_player.go:109](https://github.com/rohanthewiz/grmob/blob/master/comps/audio_player.go#L109)</small>

### type Avatar

```go
type Avatar struct {
	// Src is the image URL. Empty falls back to the initials disc.
	Src string

	// Name is the person's full name: the source of both the derived initials
	// and the accessibility label.
	Name string

	// Initials overrides what the fallback disc shows. Set it when the derived
	// pair is wrong — a mononym, a handle, a name whose ordering the
	// first-word/last-word rule gets backwards.
	Initials string

	// Size is the diameter in px; 0 means 40.
	Size float64

	// Background is the fallback disc's fill; empty uses the theme's Primary.
	// TextColor is the initials' ink; empty uses the theme's Background, which
	// is the palette's designated on-Primary color.
	Background string
	TextColor  string

	// Style is applied last, over both branches, so it can restyle the image
	// and the disc identically (a ring, a shadow, a square crop).
	Style []core.StyleProp

	// AccessibilityLabel names the avatar, overriding Name. See the type
	// comment for what happens when both are empty.
	AccessibilityLabel string
}
```

Avatar is the circular portrait that fronts a person in a list row, a header, or a comment: a remote image when there is one, and initials on a colored disc when there is not.

	comps.Avatar{Src: user.PhotoURL, Name: user.Name}   // image, labelled
	comps.Avatar{Name: "Ada Lovelace"}                  // "AL" on a disc

#### The circle

Both branches are the same square with BorderRadius = Size/2. An oversized radius would be simpler (Badge uses 999 to get a stadium at any height), but a circle needs the radius to track the diameter exactly: a fixed 999 on a square still yields a circle, yet any caller Style that changes Size would silently keep the old geometry. Deriving it means Size stays the single knob.

#### A note on non-square images

The photo is drawn with core.ContentModeFill: it covers the disc and the overflow on its longer axis is cropped, so a portrait that is not square fills the circle on every host. Under core.Image's default, Fit, it letterboxed inside the circle on the natives, and on the web (where a mode-less image was the browser's \`fill\` until N-181) it was stretched. An avatar is a face in a fixed circle, and an edge lost to the crop is worse than nothing only for a picture that is not a face; a caller with one draws its own core.Image.

#### Accessibility

Unlike ListRow, Avatar \*does\* synthesize a label, because it can: an avatar has exactly one meaning, the person it depicts, and Name is that meaning. The rule is:

	AccessibilityLabel set  -> used verbatim
	Name set                -> used as the label
	neither                 -> the node is hidden from assistive tech

The last case is the important one. An avatar with no name is decoration sitting next to text that already names the person, and an unlabeled image in that position is announced as an unhelpful "image" — or, worse, as its URL. Hiding it is the correct default rather than a fallback.

<small>[comps/avatar.go:52](https://github.com/rohanthewiz/grmob/blob/master/comps/avatar.go#L52)</small>

#### func (Avatar) Render

```go
func (a Avatar) Render(ctx *core.Context) *core.Node
```

<small>[comps/avatar.go:83](https://github.com/rohanthewiz/grmob/blob/master/comps/avatar.go#L83)</small>

### type AvatarStack

```go
type AvatarStack struct {
	// Avatars are the faces, drawn leading to trailing. Each one's Size is
	// replaced by the stack's, so a stack is one size throughout.
	Avatars []Avatar

	// Max is the most discs drawn, counting the "+N" disc. Zero or less draws
	// every face.
	Max int

	// Size is each face's diameter in px; 0 means 32, a row's worth.
	Size float64

	// Overlap is how much of each face the next one covers, as a fraction of
	// Size; 0 means 0.2. Kept below 0.5 by the reader's eye rather than by
	// the widget — past half, a face is more hidden than shown. The default is
	// set by initials rather than photos: a photo survives losing a third of
	// itself, but at 0.3 and at 0.25 the next disc and its ring cut into the
	// second letter of a two-letter pair (seen in a static export's serif,
	// the widest face any target draws). 0.2 is also what the web's common
	// avatar groups ship.
	Overlap float64

	// RingWidth is the gap drawn around each face in px; 0 means 2. Negative
	// draws no ring.
	RingWidth float64

	// RingColor is the ring's fill; empty takes the theme's Background, which
	// is right when the stack sits on the screen's own background. On a Card
	// or a Surface panel, pass that panel's fill.
	RingColor string

	// Label replaces the synthesized accessible name. See "Accessibility".
	Label string

	// Style is applied to the stack after its defaults.
	Style []core.StyleProp
}
```

AvatarStack is the overlapping row of faces that says who is in a thread, who is going, who has seen it — with a "+N" disc when there are more than fit.

	comps.AvatarStack{Avatars: attendees, Max: 4}

	  ╭──╮╭──╮╭──╮╭──╮
	 │AL││GH││KJ││+3│      Max 4 of 6: three faces and the surplus
	  ╰──╯╰──╯╰──╯╰──╯

#### A ZStack, because a Row cannot overlap

Overlap in a Row needs a negative margin or a negative gap, and neither is portable: CSS honours both, Compose's spacedBy and padding reject a negative value, and SwiftUI's stack spacing takes one but lays the row out wider than it draws. So the stack is a core.ZStack whose every layer is placed core.StackAlignStart — the leading edge, centred vertically — and pushed right by a MarginLeft that grows by one step per face. A margin on a stack layer is the same machinery Screen.Floating spends to hold a FAB off the corner, so nothing here is new to any renderer.

	stack  Width  = ring + step·(n-1),  Height = ring
	layer  2i     the ring disc,  MarginLeft(step·i)
	layer  2i+1   the avatar,     MarginLeft(step·i + RingWidth)

The stack's box is pinned, as core.ZStack asks: "start" of a box with no size is wherever the largest layer happens to end.

#### The ring is a layer, not a border

Each face sits on a disc of the theme's Background a little larger than itself, which is what cuts the face under it and keeps two photos from blurring into one. It is drawn as its own layer rather than as a border on the Avatar. When this was written a border was sized differently across targets: the natives painted it inside the box and the static export, then content-box, painted it outside, so the overlap arithmetic was off by 4px on the web. htmlout now writes a border-box rule for sized, bordered nodes, so the four agree; the layer stays because a plain Box with a width, a height and a fill needs no target to agree about anything.

#### Later faces sit on top, and the surplus last of all

Render order is paint order, so each face overlaps the one before it and the "+N" disc, drawn last, is never covered — it carries text, and a count half under a photo is a count nobody can read.

#### Max counts the surplus disc

Max is the most discs drawn, the "+N" among them, so a Max of 4 is a stack four discs wide whatever the list's length — the width a layout reserves. Six avatars under Max 4 draw three faces and "+3". Max ≤ 0 draws every face.

#### Accessibility

The stack is RoleImg with one name: "Ada Lovelace, Grace Hopper and 3 others". A facepile is a picture of who is here, and the reader wants the sentence once rather than six images announced in turn — the case RoleImg exists for (see core/role.go), and every face inside is hidden behind it. The name counts the faces that were not drawn as well as the unnamed ones, because both are people the picture stands for. Label replaces it, for a caller that wants "6 attendees" or a language other than English.

#### Theme roles read

	Faces       Avatar's own roles (Primary disc, Background initials)
	Ring        Colors.Background
	Surplus     Colors.Surface disc, TextSecondary count

<small>[comps/avatar_stack.go:79](https://github.com/rohanthewiz/grmob/blob/master/comps/avatar_stack.go#L79)</small>

#### func (AvatarStack) Render

```go
func (s AvatarStack) Render(ctx *core.Context) *core.Node
```

Render builds ZStack(ring, face, ring, face, …, ring, +N).

<small>[comps/avatar_stack.go:118](https://github.com/rohanthewiz/grmob/blob/master/comps/avatar_stack.go#L118)</small>

### type BibleStudy

```go
type BibleStudy struct {
	// Passage is the card: everything BibleVerse draws, configured the same
	// way. See "Built on BibleVerse".
	Passage BibleVerse

	// StudyURL is the address of verse's study page opened on tool, where
	// verse is a BibleVerseLine.Number and tool a BibleStudyTool.Tool. The
	// fetched passage's blb.Passage.StudyURL. Used when OnStudy is nil.
	StudyURL func(verse int, tool string) string

	// OnStudy handles a tool instead of opening StudyURL's address. The
	// sheet closes after it, as ActionSheet closes after any action.
	OnStudy func(verse BibleVerseLine, tool string)

	// Tools are the sheet's actions, top to bottom. Empty uses
	// DefaultBibleStudyTools.
	Tools []BibleStudyTool

	// Prompt replaces "Tap a verse to dig deeper on Blue Letter Bible", the
	// caption under the verses that says they can be tapped.
	Prompt string

	// HidePrompt leaves the caption out, for an app whose readers already
	// know the verses are tappable.
	HidePrompt bool

	// VerseHint replaces "Opens study tools on Blue Letter Bible", what a
	// screen reader says a verse row does.
	VerseHint string

	// CancelLabel replaces "Cancel", the sheet's way out.
	CancelLabel string
}
```

BibleStudy is a BibleVerse whose verses can be tapped to dig deeper: each verse is a row of its own, and a tap opens a sheet of Blue Letter Bible's study tools for that verse (the interlinear with Strong's numbers, cross-references, commentaries, dictionaries, other translations). The passage a study app opens on, a devotional's verse with "go deeper" under it.

	p, err := blb.Fetch(ctx, "John 3:16-18", "KJV") // off the render path
	comps.BibleStudy{
	    Passage: comps.BibleVerse{
	        Reference:   p.Reference,
	        Translation: p.Translation,
	        Verses:      lines(p.Verses), // []blb.Verse → []comps.BibleVerseLine
	        URL:         p.URL,
	    },
	    StudyURL: p.StudyURL, // a verse's study tab on BLB
	}

	┌ Box ─────────────────────────────────────────────┐
	│ ┌ Card (BibleVerse's) ─────────────────────────┐ │
	│ │ ┌ Row, button "Verse 16, For God so…" ─────┐ │ │
	│ │ │ 16  For God so loved the world, that he  │ │ │  one row per verse,
	│ │ │     gave his only begotten Son…          │ │ │  the whole row the
	│ │ └──────────────────────────────────────────┘ │ │  tap target
	│ │ ┌ Row, button "Verse 17, …" ───────────────┐ │ │
	│ │ │ 17  For God sent not his Son into…       │ │ │
	│ │ └──────────────────────────────────────────┘ │ │
	│ │ Tap a verse to dig deeper on Blue Letter…    │ │  Prompt (hidden from
	│ │                                              │ │  readers: the rows'
	│ │ John 3:16-17 (KJV)                           │ │  hint says it)
	│ │ Read on Blue Letter Bible                    │ │
	│ └──────────────────────────────────────────────┘ │
	│ ActionSheet  "John 3:17 (KJV)"                   │  sibling, not child:
	│   Interlinear & Strong's / Cross-references /    │  shown while a verse
	│   Commentaries / Dictionaries /                  │  is picked
	│   Compare translations / Cancel                  │
	└──────────────────────────────────────────────────┘

#### Built on BibleVerse

Passage is the card, configured exactly as a BibleVerse is: Reference, Translation, Verses, URL, OnOpen, LinkLabel, Loading, Error, OnRetry, RetryLabel and Style all mean what they mean there, and Loading and Error draw BibleVerse's skeleton and message. Only the quoted text changes, from one Paragraph to a row per verse, because a run inside a Paragraph can be a link but a verse-long link would colour the whole passage as one. Rows read one verse to a line, the layout BLB's own chapter view uses for the same reason: each verse is something to tap.

HideNumbers drops the numbers as it does on BibleVerse, and a single verse has none; the rows stay tappable either way. Text has no verses to study: a passage with Text and no Verses draws as the plain BibleVerse, and raises ConcernBibleStudyNoVerses.

#### Where a tool goes

OnStudy, when set, is called with the verse and the tool's key: an app that opens the study page in its own web view, or that keeps a history. Otherwise StudyURL builds the address and core.OpenURL opens it; pass the fetched passage's blb.Passage.StudyURL method. When StudyURL returns "" (a hand-built passage blb could not key), the passage's URL opens instead, so a tap never does nothing while a link exists. With neither callback the rows would be inert, so BibleStudy draws a plain BibleVerse and raises ConcernBibleStudyInert.

The tool keys are Tools' (DefaultBibleStudyTools when empty). They are opaque to the widget, which only hands them back, so a caller can point StudyURL at another site's study pages with keys of its own.

#### One hook

Which verse's sheet is open is BibleStudy's own state: no app reads or drives it, as with an Accordion's open section. So BibleStudy takes one hook slot and must be rendered unconditionally, every pass; switch it between loading, failed and loaded with Passage's fields, never by rendering it inside core.If.

#### Accessibility

Each verse row is a button named "Verse 16, " and the verse's text, with VerseHint saying what the tap does. A row's children are presentational, so the name carries the whole verse; a reader moving through the passage hears it a verse at a time, which is how a passage is read aloud. The sheet is named for the verse ("John 3:17 (KJV)"), so a reader landing in it knows which verse its tools are for.

#### Theme roles read

	Card         as BibleVerse
	Rows         Spacing.XS between them and between number and text
	Verse text   Typography.Body, Colors.TextPrimary
	Numbers      Typography.Body, Colors.TextSecondary, bold, right-aligned
	             in a gutter sized from Typography.Body.FontSize
	Prompt       Typography.Caption, Colors.TextSecondary
	Sheet        as ActionSheet

<small>[comps/bible_study.go:144](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_study.go#L144)</small>

#### func (BibleStudy) Render

```go
func (s BibleStudy) Render(ctx *core.Context) *core.Node
```

Render draws the card and the sheet beside it. It takes one hook slot, on every pass, before anything that could branch.

<small>[comps/bible_study.go:180](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_study.go#L180)</small>

### type BibleStudyTool

```go
type BibleStudyTool struct {
	// Tool is the key BibleStudy passes to StudyURL and OnStudy. For Blue
	// Letter Bible it is one of blb's Tool constants (blb.ToolCrossRefs,
	// …), which are BLB's names for the tabs of a verse's study page.
	Tool string

	// Label is the action's caption in the sheet.
	Label string
}
```

BibleStudyTool is one entry in BibleStudy's sheet: a study tool on Blue Letter Bible, opened for the tapped verse.

<small>[comps/bible_study.go:22](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_study.go#L22)</small>

#### func DefaultBibleStudyTools

```go
func DefaultBibleStudyTools() []BibleStudyTool
```

DefaultBibleStudyTools is the sheet BibleStudy shows when its Tools is empty: the five study tabs Blue Letter Bible keeps for every verse, in the order its own verse menu lists them, without Misc (images and maps that most verses have none of). The keys match blb's Tool constants; a test in blb holds the two lists together, since comps cannot import blb (see BibleVerse, "Where the text comes from"). Each call returns a fresh slice, so a caller can edit one into its own list.

<small>[comps/bible_study.go:39](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_study.go#L39)</small>

### type BibleVerse

```go
type BibleVerse struct {
	// Reference names the passage ("John 3:16"). Drawn under the text, and
	// the name the skeleton is announced by while Loading.
	Reference string

	// Translation is drawn after the reference, in parentheses ("KJV").
	// Empty leaves the parentheses out.
	Translation string

	// Verses are the passage's numbered verses. They win over Text.
	Verses []BibleVerseLine

	// Text is the passage as one run, for a source without verse numbers.
	Text string

	// HideNumbers leaves out the verse numbers of a multi-verse passage.
	HideNumbers bool

	// URL is the passage's page, opened with core.OpenURL from the link.
	// blb.Passage.URL, or blb.SearchURL(ref, translation).
	URL string

	// OnOpen handles the link instead of opening URL: an in-app reader.
	OnOpen func()

	// LinkLabel replaces "Read on Blue Letter Bible".
	LinkLabel string

	// Loading draws a skeleton in place of the text.
	Loading bool

	// Error is drawn in place of the text when it is not empty: the fetch
	// failed. It wins over Loading, so a caller that forgets to clear
	// Loading on failure still shows why.
	Error string

	// OnRetry adds a Retry button under Error.
	OnRetry func()

	// RetryLabel replaces "Retry".
	RetryLabel string

	// Style is applied to the card after the widget's own props.
	Style []core.StyleProp
}
```

BibleVerse is a passage of scripture on a card: the text, the reference under it, and a link to the passage on Blue Letter Bible. The verse of the day on a home screen, the passage a devotional opens with, a reference in a study app tapped to see what it says.

	p, err := blb.Fetch(ctx, "John 3:16", "KJV") // off the render path
	comps.BibleVerse{
	    Reference:   p.Reference,
	    Translation: p.Translation,
	    Verses:      lines(p.Verses), // []blb.Verse → []comps.BibleVerseLine
	    URL:         p.URL,
	}

	┌ Card ──────────────────────────────────────────┐
	│  16 For God so loved the world, that he gave   │  Paragraph: a number run
	│  his only begotten Son… 17 For God sent not    │  per verse (two or more),
	│  his Son into the world…                       │  then the verse's text
	│                                                │
	│  John 3:16-17 (KJV)                            │  Text, Caption, bold
	│  Read on Blue Letter Bible                     │  Link → URL / OnOpen
	└────────────────────────────────────────────────┘

	Loading: the Paragraph is a 3-line Skeleton.
	Error:   the Paragraph is the message (RoleStatus) and, with OnRetry,
	         an outlined Retry button.

#### Where the text comes from

The caller. The widget fetches nothing: comps is pure view code and is compiled into every browser build, where a network client would cost size for apps that never quote a verse. The blb package does the fetching, from Blue Letter Bible's ScriptTagger feed, and returns the reference, the numbered verses and the passage's address; the call above is the whole integration. hooks.UseAsync is the natural driver: its Loading, Err and Reload map onto Loading, Error and OnRetry, and it cancels a fetch whose reference has changed. A goroutine or an effect that sets Loading while it runs and Error if it fails does the same by hand.

Text is for a passage that arrives as one string (a stored quote, another source). When Verses has any lines it wins, as a slot wins over a simple field elsewhere in comps.

#### Verse numbers

Drawn before each verse when there are two or more, in the secondary text colour and bold, the way a printed Bible sets them; a single verse has no number, since the reference under it already says which one it is. HideNumbers drops them for a passage read as prose. A reader hears the number before each verse, which is how a passage is read aloud too.

#### The link back

Blue Letter Bible serves its text to embedders on the understanding that it links back, so the link is drawn whenever there is somewhere for it to go: OnOpen if set (an in-app reader), else URL, opened with core.OpenURL. With neither the link is left out rather than drawn inert. blb.SearchURL builds a working address from a reference alone, for the case where the fetch failed and Passage.URL never arrived.

BibleStudy is this card with each verse a row to tap, opening a sheet of BLB's study tools (interlinear, cross-references, commentaries) for it.

#### No hooks

Everything is the caller's, so BibleVerse may be rendered conditionally.

#### Theme roles read

	Card         the theme's Card base, Spacing.SM between the parts
	Verse text   Typography.Body, Colors.TextPrimary
	Numbers      Colors.TextSecondary, bold
	Reference    Typography.Caption, Colors.TextSecondary, bold
	Error        Typography.Body, Colors.Error
	Link         as Link: Colors.Primary's ink tone

<small>[comps/bible_verse.go:96](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_verse.go#L96)</small>

#### func (BibleVerse) Render

```go
func (v BibleVerse) Render(ctx *core.Context) *core.Node
```

Render draws the card. It takes no hook slot.

<small>[comps/bible_verse.go:143](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_verse.go#L143)</small>

### type BibleVerseLine

```go
type BibleVerseLine struct {
	Number int
	Text   string
}
```

BibleVerseLine is one numbered verse of a BibleVerse. It has the shape of blb.Verse, so a fetched passage converts with a loop (see BibleVerse).

<small>[comps/bible_verse.go:17](https://github.com/rohanthewiz/grmob/blob/master/comps/bible_verse.go#L17)</small>

### type Compass

```go
type Compass struct {
	// Heading is the bearing to draw, in degrees clockwise from north. Any
	// value works: it is normalised for the readout and the spoken label, and
	// applied as-is to the rotation (see core.Style.Rotate on winding).
	Heading float64

	// Size is the rose's diameter in px; 0 means 160.
	Size float64

	// ShowDegrees adds the numeric readout under the rose — "312° NW". Off by
	// default: a compass beside a map is a picture, and the number is noise
	// until something asks for it.
	ShowDegrees bool

	// Background is the rose's fill and Color its lettering and border; empty
	// uses the theme's Surface and TextSecondary. NorthColor inks the N and
	// the index mark, and defaults to the theme's Primary — north is the one
	// letter a reader looks for, and the accent is what makes it findable
	// while the rose is turning.
	Background string
	Color      string
	NorthColor string

	// Style is applied last, to the outer column, so a caller can space the
	// widget or give the whole thing a margin without reaching inside it.
	Style []core.StyleProp

	// AccessibilityLabel overrides the spoken bearing. See the type comment.
	AccessibilityLabel string
}
```

Compass draws a bearing as a compass rose: a round card lettered N/E/S/W that turns so its N points the way north actually is, under a fixed index mark at the top showing where the device is pointing.

	h := hooks.UseHeading(ctx)
	comps.Compass{Heading: h.Magnetic, ShowDegrees: true}

	      ┌──▼───┐        index mark — fixed, over the rose's rim
	      │   N  │        the rose turns by -Heading, so N stays
	      │ W   E│        pointing at north while the device turns
	      │   S  │
	      └──────┘
	      312° NW         optional readout

#### Which half turns

Two conventions exist and they are not interchangeable. A magnetic compass has a fixed card and a needle that swings to north. A navigation compass — what every phone ships — turns the whole card and keeps a fixed index at twelve o'clock, so the bearing is read where the index crosses the rose. This is the second one, because the second one answers the question a phone user is asking ("which way am I facing", read off the top) rather than the question a hiker with a paper map is asking ("where is north").

The rose therefore rotates by \*minus\* the heading. Turning the device clockwise increases the heading, and the rose must turn counter-clockwise by the same amount to keep pointing at the same piece of the world.

#### Where the index mark sits, and where it used to

On the rose's rim, at twelve o'clock, drawn over it — which is where a compass index belongs and where this one could not go for as long as core had no z-axis container. Box stacks its children vertically on all four targets (settled deliberately — see the "Box overlay divergence" note in core.Box), and CSS absolute positioning is a declared web-only prop neither native renderer reads, so anything drawn \*over\* the rose would have been a web-only widget wearing a portable name. The mark was parked in the row above instead, costing a glyph of height and reading as a separate thing pointing at the dial rather than as part of it.

core.ZStack is that container, and this is its first consumer. The dial is a stack of two layers — the rose, then the mark, which asks for the top with core.StackAlign because a ZStack centres every layer that says nothing.

The mark used to be wrapped in a full-height column justifying its child to the start, which is the escape core.ZStack documented while it had no per-child alignment. This widget being its only consumer is what kept the prop out; StackAlign is the second half of that argument arriving.

The rose's inset went from half a letter to a whole one to make room. The mark's glyph is three quarters of a letter tall, so a ring that deep is what keeps N clear of it at heading zero — the one bearing where the two deliberately coincide, since an index pointing at N is exactly what facing north looks like.

#### A float, not a core.Heading

The field is a bearing in degrees rather than the sensor's own struct, so the widget also draws a bearing that has nothing to do with the compass — the direction of a route leg, a wind reading, the way a photograph was taken. hooks.UseHeading hands over the sensor's; anything else can hand over its own, and neither has to know about the other.

#### Accessibility

The rose is four letters whose positions carry the meaning, which is exactly the content a screen reader cannot convey: read aloud in tree order it is "N W E S", turning or not. So the whole widget announces once, as a spoken bearing ("Heading 312 degrees, northwest"), and every part inside it is hidden. AccessibilityLabel overrides the sentence for a caller whose bearing means something more specific than a heading.

The container takes core.RoleImg, and it is still the right value now that the two web exporters supply core.RoleGroup to any named container that has none (see core.RoleGroup). Both make the label legal — ARIA forbids an accessible name on a generic element, which is what a plain core layout node exports as, so the label alone was dropped by screen readers on both web targets while both natives read it out. What only \`img\` says is the part this widget depends on: a picture standing in for one fact, whose parts a reader should not read. \`group\` names its children and leaves them readable, which for a rose is "Heading 312 degrees, northwest" followed by "N W E S".

<small>[comps/compass.go:90](https://github.com/rohanthewiz/grmob/blob/master/comps/compass.go#L90)</small>

#### func (Compass) Render

```go
func (c Compass) Render(ctx *core.Context) *core.Node
```

<small>[comps/compass.go:121](https://github.com/rohanthewiz/grmob/blob/master/comps/compass.go#L121)</small>

### type Countdown

```go
type Countdown struct {
	// Until is the deadline. The widget draws the time from now to here,
	// clamped at zero.
	Until time.Time

	// OnDone is called once when the deadline passes, from the hook's effect
	// and so on its own goroutine. Nil is a display-only countdown, which
	// also stops ticking the moment it is hidden.
	OnDone func()

	// Format writes the digits. It receives the remaining time already
	// rounded up to a whole second — the same number the default writes — so
	// a custom format cannot disagree with the widget about which second it
	// is showing. Nil uses the phone-timer format: M:SS under an hour,
	// H:MM:SS at or over one.
	Format func(time.Duration) string

	// Size is the digits' font size in px; 0 means 40, as in DigitalClock.
	Size float64

	// Color inks the digits; empty uses the theme's TextPrimary.
	Color string

	// Hidden removes the widget from display, which also stops its tick
	// unless OnDone is still owed. Prefer it to leaving the widget out of the
	// tree; see "It holds hooks".
	Hidden bool

	// AccessibilityLabel overrides the spoken remaining time.
	AccessibilityLabel string

	// Style is applied last, to the digits.
	Style []core.StyleProp
}
```

Countdown draws the time left until a deadline, one tick a second, and reports once when it runs out.

	comps.Countdown{Until: expiresAt, OnDone: func() { code.Set("") }}

	  2:59      the digits, in DigitalClock's face

It is the half of the clock family that watches a \*duration\* rather than an instant: an alarm row that wants to say how long until it rings, a one-time-code field that wants to say how long the code is good for, a rest timer between sets. Stopwatch, below, is the same widget counting the other way.

#### It holds hooks, so it is not conditional-safe

Unlike DigitalClock — which takes a time.Time and holds nothing — a countdown has to know what "now" is, so it owns a tick. That makes it a hook caller, with the rule Accordion and Snackbar document: render it in a stable position on every pass and drive Hidden, rather than wrapping it in a core.If. A hidden countdown is Display none, so it costs no pixels.

#### What the tick is, and what it is not

The tick is hooks.UseIntervalWhile with an empty callback: the widget reads the clock itself in Render, so all a tick has to do is bring the render back. It runs only while there is a reason for it:

	state                       ticking
	────────────────────────    ───────
	counting, visible           yes
	counting, Hidden            only if OnDone is set
	finished                    no
	Hidden and no OnDone        no

The middle row is the one worth stating. Hiding a countdown removes the first reason to tick (nothing to draw) but not the second (somebody is waiting to be told it ran out), so a hidden countdown that owes an OnDone keeps counting. A hidden one that owes nothing stops dead.

#### Why not hooks.UseNow

UseNow is the clock hook and aligns its ticks to the wall clock, so a DigitalClock changes its seconds digit when the phone's status bar does. A countdown has no such phase to share: its own boundaries fall at Until minus a whole number of seconds, which is a phase nothing else on the screen is on. There being nothing to align to, the cheaper hook wins — and UseNow cannot be paused, which the table above needs.

The visible consequence is that the deadline is noticed on the first tick at or after it, so the digits reach 0:00 up to a second late. The reading is rounded \*up\* to compensate, which makes the lag conservative rather than arbitrary: a Countdown never tells you that you have less time left than you do.

#### OnDone comes from the effect, not from the render

A render pass is not a place to run a handler — it may run more than once for one state, it runs while the tree is being built, and a handler that set state from inside it would re-enter the renderer. So OnDone is a hooks.UseEffect keyed on whether the deadline has passed, which gives it exactly the semantics the name implies:

	remaining  5s ──── 4s ──── … ──── 1s ──── 0 ──── 0 ──── 0
	deps       false   false         false   true   true   true
	OnDone      ·       ·             ·      fire    ·      ·

Once per crossing, on the tick that crosses, off the render goroutine. Two consequences follow from "per crossing" rather than "per widget":

  - A Countdown whose Until is already in the past when it first renders fires immediately. That is the correct reading of a deadline restored from disk while the app was closed, and it is why the zero Until is a concern rather than a quiet no-op.
  - Moving Until forward re-arms it. A restart is Until: time.Now().Add(d) and nothing else; the widget needs no reset call.

OnDone is a display-grade signal and not a scheduler. It only fires while the widget is rendered and the app is running, and it is late by up to one tick. Something that must happen at a time whether or not anyone is looking belongs in the alarm package and hooks.UseAlarms.

#### Accessibility

The digits are one element with RoleImg and a spoken label — "4 minutes 12 seconds remaining", "Time is up" — for the reason DigitalClock gives: read as text, "4:12" is punctuation, and RoleImg is what makes a label survive on the web. The label is not a live region, so a screen reader is not told the new number every second; a caller who wants the announcement puts the Countdown beside its own core.RoleStatus text.

#### Theme roles read

	Digits   Colors.TextPrimary, unless Color says otherwise

<small>[comps/timers.go:122](https://github.com/rohanthewiz/grmob/blob/master/comps/timers.go#L122)</small>

#### func (Countdown) Render

```go
func (c Countdown) Render(ctx *core.Context) *core.Node
```

Render reads the clock once, arms the tick and the effect, and draws the digits.

<small>[comps/timers.go:159](https://github.com/rohanthewiz/grmob/blob/master/comps/timers.go#L159)</small>

### type DigitalClock

```go
type DigitalClock struct {
	// Time is the instant to draw, in the location it should be read in.
	Time time.Time

	// Hour24 draws 22:42 instead of 10:42 PM.
	Hour24 bool

	// ShowSeconds adds :07 to the digits. Off by default: a clock that only
	// changes once a minute can be driven by hooks.UseNow(ctx, time.Minute).
	ShowSeconds bool

	// ShowDate adds a line with the weekday, month and day.
	ShowDate bool

	// Size is the digits' font size in px; 0 means 40. The AM/PM marker and
	// the date line scale from it.
	Size float64

	// Color inks the digits; empty uses the theme's TextPrimary. The date line
	// always uses TextSecondary, so it reads as subordinate.
	Color string

	// Style is applied last, to the outer column.
	Style []core.StyleProp

	// AccessibilityLabel overrides the spoken time.
	AccessibilityLabel string
}
```

DigitalClock draws a time as digits, with an optional date line under them.

	now := hooks.UseNow(ctx, time.Second)
	comps.DigitalClock{Time: now, ShowSeconds: true, ShowDate: true}

	    10:42:07 PM         digits, with the AM/PM marker set smaller
	 Wednesday, September 16    optional date

#### A time, not a ticker

The widget draws whatever Time it is handed and holds no hooks, so it can be rendered conditionally, tested at a fixed instant, and fed a time that is not "now here" (a world clock is Time: now.In(tokyo)). hooks.UseNow is the ticker; its doc explains why it aligns to the wall clock rather than to mount.

#### Accessibility

Read in tree order the parts are "10:42:07", "PM", "Wednesday, September 16" — three stops for one fact. So the whole widget is one element that announces a sentence, with its parts hidden, the same shape Compass uses and for the same reason: RoleImg is what makes the label survive on the web (see Compass's Accessibility section).

#### Known limit

core.Style has no font family, so the digits are the platform's proportional ones and the line's width can change by a pixel or two as the digits do. Centring (the default alignment here) keeps that from reading as a jitter at either edge.

<small>[comps/clock.go:41](https://github.com/rohanthewiz/grmob/blob/master/comps/clock.go#L41)</small>

#### func (DigitalClock) Render

```go
func (c DigitalClock) Render(ctx *core.Context) *core.Node
```

<small>[comps/clock.go:70](https://github.com/rohanthewiz/grmob/blob/master/comps/clock.go#L70)</small>

### type Discussion

```go
type Discussion struct {
	// Title heads the section ("12 comments"). Empty draws no heading.
	Title string

	// HeadingLevel is the Title's tier; zero is 2.
	HeadingLevel int

	// Comments are the top-level comments, in the order to draw them.
	Comments []DiscussionComment

	// OnReply reports the key of the comment whose Reply was tapped. Nil
	// draws no Reply buttons.
	OnReply func(key string)

	// OnLike reports the key of the comment whose Like was tapped. Nil draws
	// each count as text rather than a toggle.
	OnLike func(key string)

	// ReplyingTo is the key Composer is drawn under. Empty draws it at the
	// top.
	ReplyingTo string

	// Composer is the reply or new-comment box. Nil draws none. It must be
	// hook-free; see Hooks.
	Composer core.View

	// MaxDepth caps the indent at this many levels of replies. Zero is 4.
	MaxDepth int

	// InitiallyCollapsed starts every thread with its replies folded. It
	// seeds the widget's state on the first pass only.
	InitiallyCollapsed bool

	// EmptyText replaces "No comments yet." when Comments is empty.
	EmptyText string

	// ReplyLabel replaces "Reply", LikeLabel "Like" and DeletedText
	// "This comment was deleted.".
	ReplyLabel  string
	LikeLabel   string
	DeletedText string

	// Style is applied to the outer column after the widget's own props.
	Style []core.StyleProp
}
```

Discussion is a threaded comment section: comments, their replies indented under them with a thread line, a Reply and a Like on each, and threads that fold away. The comments under an article, a forum topic, the Q&A on a course lesson.

	comps.Discussion{
	    Title:      "12 comments",
	    Comments:   comments,                 // []comps.DiscussionComment, a tree
	    OnReply:    func(key string) { replyingTo.Set(key) },
	    OnLike:     toggleLike,
	    ReplyingTo: replyingTo.Get(),
	    Composer:   comps.InputRow{Value: draft.Get(), OnChange: draft.Set, OnSubmit: post, …},
	}

	┌ Column ────────────────────────────────────────────────┐
	│ 12 comments                                 heading 2  │
	│ ┌ Column role=list ──────────────────────────────────┐ │
	│ │ (A) Ana · 2h                    listitem, level 1  │ │
	│ │     Has anyone tried the new build?                │ │
	│ │     Reply   ♡ 3   ▾ 2 replies                      │ │
	│ │  │ ┌ role=list ───────────────────────────────────┐│ │
	│ │  │ │ (B) Ben · 1h               listitem, level 2 ││ │
	│ │  │ │     Works on my Pixel.                       ││ │
	│ │  │ │     Reply   ♥ 1                              ││ │
	│ │  │ │     [ Composer, when ReplyingTo is Ben's ]   ││ │
	│ │  │ └──────────────────────────────────────────────┘│ │
	│ └────────────────────────────────────────────────────┘ │
	└────────────────────────────────────────────────────────┘

#### Who holds what

The comments are the caller's: they are server state other people change, as Poll's counts are. OnLike reports the key and the caller flips Liked and the count when its data comes back; OnReply reports the key and the caller sets ReplyingTo, which places Composer under that comment. With ReplyingTo empty the Composer, if any, is at the top, for a new thread. Posting is the Composer's business; the widget never sees the draft.

Which threads are folded is the widget's own, Accordion's open/closed by another name: no application wants to read or persist it. A thread that holds the ReplyingTo comment is drawn open whatever its state, so the composer can never be folded away under the reader.

#### Hooks

Discussion takes one hook (the folded set), so it must be rendered unconditionally, every pass. Composer moves from comment to comment as ReplyingTo changes, so it must be hook-free: an InputRow over the caller's own draft state, as above, is the shape.

#### Depth

Each level of replies is indented by a thread line, up to MaxDepth levels; deeper replies keep that indent rather than walking off a phone's screen. A reply drawn at a capped depth is still a level deeper in the outline (below), so nothing is lost to a reader who cannot see the indent.

#### Accessibility

The structure is a list of lists: each level of replies is a core.RoleList whose items carry core.AccessibilityNestingLevel, which the web states as aria-level ("level 2") and Android and iOS cannot express at all. For those two the header row is named with what the indent says, "Ben, reply to Ana, 1h". The name is dropped on the web, where the level already says it, and announced on both natives.

Like is a Chip, a toggle: one stable name, "Like, 3", and its state as selected. Reply is named "Reply to Ana", since a column of identical "Reply" buttons is no help to a reader moving from control to control. The fold is the package's disclosure: a button that states expanded or collapsed and is named by its count, "2 replies".

#### Theme roles read

	Author       Typography.Body, bold, Colors.TextPrimary
	Time         Typography.Caption, Colors.TextSecondary
	Body         Typography.Body, Colors.TextPrimary
	Deleted      Typography.Body, italic, Colors.TextSecondary
	Thread line  Colors.Border, centred under the avatar
	Fold         Typography.Caption, Colors.Primary's ink tone
	Gaps         Spacing.XS inside a comment, Spacing.MD between comments

<small>[comps/discussion.go:128](https://github.com/rohanthewiz/grmob/blob/master/comps/discussion.go#L128)</small>

#### func (Discussion) Render

```go
func (d Discussion) Render(ctx *core.Context) *core.Node
```

Render draws the discussion. It takes one hook slot; see Hooks.

<small>[comps/discussion.go:175](https://github.com/rohanthewiz/grmob/blob/master/comps/discussion.go#L175)</small>

### type DiscussionComment

```go
type DiscussionComment struct {
	// Key identifies the comment for as long as it exists: a server ID, not
	// an index. It names the comment to OnReply and OnLike, keys its row,
	// and is what ReplyingTo is compared with.
	Key string

	// Author is drawn bold over the body; AvatarSrc, when set, is their
	// picture, and their initials are drawn otherwise.
	Author    string
	AvatarSrc string

	// Time is drawn as given, after the author ("2h", "Mar 4").
	Time string

	// Body is the comment's text.
	Body string

	// Likes is the count, Liked whether the reader is one of them.
	Likes int
	Liked bool

	// Deleted draws DeletedText in place of Body and offers no Reply or Like,
	// but keeps the comment's place and its replies: a deleted comment in
	// the middle of a thread is the context its replies were written in.
	Deleted bool

	// Replies are the answers to this comment, oldest first, each of which
	// may have replies of its own.
	Replies []DiscussionComment
}
```

DiscussionComment is one comment and the replies under it.

<small>[comps/discussion.go:16](https://github.com/rohanthewiz/grmob/blob/master/comps/discussion.go#L16)</small>

### type DoNotDisturbSettings

```go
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
```

DoNotDisturbSettings edits a core.DoNotDisturb: a switch, and while it is on, Vibrate or Silent for each of the two contact groups.

	comps.DoNotDisturbSettings{
	    Value:    quiet.Get(),
	    OnChange: quiet.Set,
	    Access:   hooks.UsePermissionLive(ctx, permission.DoNotDisturb),
	}

	┌ Column ──────────────────────────────────────────┐
	│  Do Not Disturb                          ( ●──)  │  SwitchRow
	│  Starred contacts vibrate, others are silent     │
	│                                                  │  ─┐
	│  Priority                 [ Vibrate ][ Silent ]  │   │
	│  Starred contacts                                │   │ while On
	│  Others                   [ Vibrate ][ Silent ]  │   │
	│  Everyone else                                   │  ─┘
	│  This app needs access to …   [Allow in Settings]│  while On and refused
	└──────────────────────────────────────────────────┘

comps.Timer draws one for the timer's own setting. It stands alone for an app that holds calls for some other reason and calls core.SetDoNotDisturb itself.

#### It edits a value and turns nothing on

The widget is controlled and has no hooks, so it may be rendered conditionally. What it draws is what the app asked for; hooks.UseTimer or core.SetDoNotDisturb is what tells the phone.

#### One choice can move the other

Priority contacts are never quieter than everyone else, because the platform has no such setting (core/donotdisturb.go). So choosing Vibrate for Others moves Priority to Vibrate, and choosing Silent for Priority moves Others to Silent. OnChange receives both at once, and the rows always show what the phone will do.

#### Access

Android lets an app do this only after the user allows it on a Settings page. Pass permission.DoNotDisturb's status and the widget says what is missing: a refusal adds a line and a button that opens the page, and a platform with no such capability (iOS, browsers) draws the switch disabled with the reason under it. Left at its zero value, no claim is made.

#### Accessibility

The switch is SwitchRow's, named by the title with the summary as its hint. Each choice is a toggle button named with its group ("Priority, Vibrate"), since "Vibrate" alone is said twice on this screen.

#### Theme roles read

	Rows       SwitchRow's and ListRow's: Typography.Body and Caption
	Choices    Chip's
	Refusal    Typography.Caption, Colors.TextSecondary
	Gaps       Spacing.SM

<small>[comps/do_not_disturb.go:70](https://github.com/rohanthewiz/grmob/blob/master/comps/do_not_disturb.go#L70)</small>

#### func (DoNotDisturbSettings) Render

```go
func (d DoNotDisturbSettings) Render(ctx *core.Context) *core.Node
```

<small>[comps/do_not_disturb.go:88](https://github.com/rohanthewiz/grmob/blob/master/comps/do_not_disturb.go#L88)</small>

### type ECLevel

```go
type ECLevel string
```

ECLevel is a QR Code's error-correction level: how much of the symbol is redundancy, and so how much of it may be covered, smudged or reflected off and still read.

A string enum with an empty zero value, the package's idiom (see Variant), so that adding the field to an existing QRCode changes nothing. The values are the specification's own one-letter names, which is what every other QR tool a developer will compare against prints.

<small>[comps/qr_code.go:16](https://github.com/rohanthewiz/grmob/blob/master/comps/qr_code.go#L16)</small>

```go
const (
	// ECDefault is the zero value and means ECMedium.
	ECDefault ECLevel = ""

	// ECLow recovers about 7% of the symbol, ECMedium about 15%, ECQuartile
	// about 25% and ECHigh about 30%.
	ECLow      ECLevel = "L"
	ECMedium   ECLevel = "M"
	ECQuartile ECLevel = "Q"
	ECHigh     ECLevel = "H"
)
```

### type ExpandableText

```go
type ExpandableText struct {
	// Text is the full text.
	Text string

	// Lines is the collapsed cap; 0 means 3.
	Lines int

	// ToggleAfter is the length in runes past which the text is capped and
	// the toggle shown; 0 means Lines × 40, negative always shows it. See
	// "When the toggle shows".
	ToggleAfter int

	// MoreLabel and LessLabel caption the toggle; empty gives "Read more"
	// and "Read less". MoreLabel is also its accessible name in both states.
	MoreLabel, LessLabel string

	// Style is applied to the text after its defaults.
	Style []core.StyleProp
}
```

ExpandableText is body text capped at a few lines, with a "Read more" that opens it in place and a "Read less" that closes it again: a product description, a review, the summary of an episode.

	comps.ExpandableText{Text: episode.Summary, Lines: 3}

	┌ Column ────────────────────────────────────────────┐
	│ The third episode follows the team to the coast,   │  core.MaxLines(3)
	│ where the survey that was meant to take a week     │  while collapsed
	│ turns into a month of weather, tides and a …       │
	│ [ Read more ]                                      │  ghost, aria-expanded
	└────────────────────────────────────────────────────┘

#### When the toggle shows: a threshold, because nothing measures

The honest rule is "show Read more when the cap actually cut something", and no host can say whether it did: that is a rendered height, the layout measurement Tooltip is blocked on. A toggle that is always there shows "Read more" under a two-line paragraph, which opens onto nothing.

So the rule is a length the caller can tune. The toggle shows when the text has more than ToggleAfter characters (runes) — by default Lines × 40, about what fits a phone's line of body text. A caller who knows better states it: a negative ToggleAfter always shows the toggle, a very large one never does. Where the estimate is wrong the failure is mild in both directions: a toggle that reveals a few more words, or a paragraph a line longer than the cap that is simply shown in full — collapsed with no toggle means no cap, since a cap with no way to lift it would hide the end of the text for good.

#### The open state is the widget's

Whether the text is open is held here, in a hook — no application wants it, PasswordField's test — so render an ExpandableText unconditionally, in a stable position.

#### Accessibility

The text node carries the whole string on every target; the cap is visual only (a screen reader reads a clamped Text in full on the web, and VoiceOver and TalkBack read a lineLimit / maxLines Text's full content). The toggle is a button whose name stays "Read more" and whose expanded state is stated with core.AccessibilityExpanded — aria-expanded — so the name does not flip between two different-sounding buttons. See PasswordField's "Accessibility" for the same rule.

#### Theme roles read

	Text     Typography.Body
	Toggle   a ghost Button (Primary's ink tone)
	Gap      Spacing.XS

<small>[comps/expandable_text.go:60](https://github.com/rohanthewiz/grmob/blob/master/comps/expandable_text.go#L60)</small>

#### func (ExpandableText) Render

```go
func (e ExpandableText) Render(ctx *core.Context) *core.Node
```

Render draws the text and, when it is long enough, the toggle. It takes one hook, the open state.

<small>[comps/expandable_text.go:82](https://github.com/rohanthewiz/grmob/blob/master/comps/expandable_text.go#L82)</small>

### type Gallery

```go
type Gallery struct {
	// Items are the cards, in order.
	Items []GalleryItem

	// State is the gallery's state. Owned (Controlled false), it is read on
	// the first pass only, to open on a given card or flipped; controlled,
	// it is what is drawn on every pass.
	State GalleryState

	// Controlled makes State the caller's: every change goes through
	// OnChange, and nothing changes until the caller passes a new State.
	Controlled bool

	// OnChange receives every change, in both modes. Controlled with a nil
	// OnChange reports ConcernGalleryFrozen.
	OnChange func(GalleryState)

	// Look selects the visual style; see "Looks". The zero value follows
	// the app's theme.
	Look GalleryLook

	// CardTheme replaces the theme the card is rendered under, for any
	// Look. Nil uses the Look's own: the app's theme for theme and minimal,
	// core.DarkTheme for cinema, core.DefaultTheme for polaroid.
	CardTheme *core.Theme

	// Motion configures every animation; see "Motion is a field".
	Motion GalleryMotion

	// Indicator selects what sits between the arrows. The zero value is
	// dots for up to ten cards and a "3 / 12" counter beyond that.
	Indicator GalleryIndicator

	// Zoom selects what zooming does; see "Zoom". The zero value grows the
	// card in place.
	Zoom GalleryZoom

	// Wrap lets Previous on the first card go to the last and Next on the
	// last go to the first. Without it the arrows stop at the ends (and are
	// disabled there). Autoplay always wraps.
	Wrap bool

	// Autoplay advances to the next card after each card has been shown
	// this long. Zero leaves the cards still. Moving by hand restarts the
	// delay. It pauses while a card is flipped or zoomed, and a pause button
	// is drawn whenever it is set.
	Autoplay time.Duration

	// Height is the stage's height in px; 0 means 360.
	Height float64

	// ZoomedHeight is the stage's height while zoomed in place, or the
	// Lightbox picture's height for GalleryZoomFullscreen. 0 means one and a
	// half times Height in place, and the Lightbox's own default fullscreen.
	ZoomedHeight float64

	// DescriptionLines caps the description on the front of the card; the
	// back always shows all of it. 0 means 2; negative means no cap.
	DescriptionLines int

	// HeadingLevel is the card title's heading level. 0 means 2, a section
	// of a screen, as a Card title is.
	HeadingLevel int

	// OnAction is called by the action button with the current item. Nil
	// opens the item's ActionURL. See "Learn more and Share".
	OnAction func(item GalleryItem, index int)

	// OnShare is called by the share button with the current item. Nil opens
	// the system share sheet, or the clipboard where there is none. See
	// "Learn more and Share".
	OnShare func(item GalleryItem, index int)

	// HideControls removes the row of tool buttons and the action button
	// under the stage, for a purely visual gallery. The arrows, the
	// indicator and the tap zones stay.
	HideControls bool

	// Labels are the spoken and visible words; empty fields are English
	// defaults.
	Labels GalleryLabels

	// Style is applied to the root column after its defaults.
	Style []core.StyleProp

	// StageStyle is applied to the stage after its defaults, so it can
	// round, colour or border the stage.
	StageStyle []core.StyleProp

	// CardStyle is applied to every card's frame after the Look's props.
	CardStyle []core.StyleProp
}
```

Gallery is an immersive picture viewer: one large card at a time, each with a title, a subtitle and a description over its picture, a back face of details it flips over to, a zoom, a share and a "Learn more" action. The visual style, the motion and every label are fields, and each field's zero value is a reasonable default, so the shortest call is a working gallery:

	comps.Gallery{Items: []comps.GalleryItem{
	    {Src: "https://…/fjord.jpg", Alt: "A fjord at dawn",
	        Title: "Geirangerfjord", Subtitle: "Norway",
	        Description: "A fifteen-kilometre arm of the Storfjord…",
	        Details:   []comps.KeyValue{{Key: "Length", Value: "15 km"}},
	        ActionURL: "https://en.wikipedia.org/wiki/Geirangerfjord",
	        ShareURL:  "https://example.com/p/fjord"},
	}}

Every setting at once, with the state owned by the caller:

	view := core.NewState(ctx, comps.GalleryState{})
	comps.Gallery{
	    Items:      items,
	    Controlled: true, State: view.Get(), OnChange: view.Set,
	    Look:       comps.GalleryLookCinema,
	    Motion:     comps.GalleryMotion{Transition: comps.GalleryTransitionDeck,
	        Flip: comps.GalleryFlipRise, DurationMs: 450, Easing: core.EaseOut},
	    Indicator:  comps.GalleryIndicatorThumbnails,
	    Zoom:       comps.GalleryZoomFullscreen,
	    Autoplay:   6 * time.Second,
	    Wrap:       true,
	    OnAction:   func(it comps.GalleryItem, i int) { core.Push(ctx, detail(it)) },
	    OnShare:    func(it comps.GalleryItem, i int) { myShareSheet(it.ShareURL) },
	}

The tree:

	┌ Column  role=group "Gallery", then Style ──────────────────────────┐
	│ ┌ ZStack stage  Height (→ ZoomedHeight), clipped, OnSwipe, StageStyle │
	│ │ ┌ Keyed card layer × n, last item first ───────────────────────┐ │ │
	│ │ │ Box 100%×100%, inset; Translate/Opacity/Rotate per Motion    │ │ │
	│ │ │ └ Theme(card theme) ─ ZStack frame, then CardStyle           │ │ │
	│ │ │     ├ front ZStack: picture (Fill) + caption band at bottom  │ │ │
	│ │ │     └ back Scroll: title, description, Details | Back        │ │ │
	│ │ └──────────────────────────────────────────────────────────────┘ │ │
	│ │ ┌ Row tap zones (hidden from readers; gone while flipped) ─────┐ │ │
	│ │ │  ‹ previous  │   tap: flip · hold: zoom   │   next ›         │ │ │
	│ │ └──────────────────────────────────────────────────────────────┘ │ │
	│ └─────────────────────────────────────────────────────────────────┘ │
	│ ┌ Row ──────────────────────────────────────────────────────────┐   │
	│ │ [‹]          ● ━━ ● ●   (dots | 3 / 12 | thumbnails)      [›] │   │
	│ └───────────────────────────────────────────────────────────────┘   │
	│ ┌ Row (wraps) ──────────────────────────────────────────────────┐   │
	│ │ [⟲ Details] [⤢ Zoom] [↗ Share] [❚❚]            [Learn more]  │   │
	│ └───────────────────────────────────────────────────────────────┘   │
	│  Lightbox (Zoom == GalleryZoomFullscreen only)                      │
	└─────────────────────────────────────────────────────────────────────┘

#### Every card is in the tree, and moving between them is a style patch

Each card is a layer of one ZStack, rendered on every pass and moved into place with core.Translate, core.Opacity and core.Rotate under a core.Transition. Changing the current card therefore changes only styles: each target sees an old style and a new one on a node that is displayed both before and after, and animates between them on its own frame clock (CSS transitions, Compose, SwiftUI). Nothing is stepped from Go and nothing crosses the bridge per frame, which is Drawer's "It slides" argument applied to n panels instead of one.

The alternative was to render only the current card (and maybe its neighbours). A card that enters the tree has no "before" style to animate from, so it would appear rather than arrive, and a jump from card 1 to card 9 through the thumbnails would need a different path from a step. The cost of keeping every card is composition: a gallery of a few dozen pictures is cheap, a few hundred should be paged by the caller.

The layers are emitted last item first, so that earlier cards draw over later ones. Slide and fade do not care about the order, but the deck does: the current card has to sit on top of the cards fanned out behind it, and core.ZIndex is honoured on the web only. A fixed order also means the layers never move between passes, which would cost the diff a reorder and the targets their transitions.

#### Motion is a field, and "none" is one of its values

Motion.Transition picks how cards change:

	slide (zero)  the next card slides in from the trailing edge as the
	              current one leaves by the leading edge; both fade so a jump
	              of several cards does not drag the ones between across
	fade          a crossfade in place
	deck          the following cards are fanned out behind the current one
	              at small alternating angles; the current card flies off to
	              the leading edge, and Previous brings it back on top
	none          cards swap with no motion

Motion.Flip picks how the back face appears: a crossfade (zero), a rise from the bottom edge, a turn, or none. Every duration is a field whose zero is a default, whose negative snaps, and which shares one Easing. Under the platform's reduce-motion setting every one of them snaps whatever it says, which is core.Transition's rule and is not overridable here.

The turn is a real one: the card turns over about its vertical centre line, in perspective, frame and all, with core.RotateY and core.BackfaceHidden (each face its own layer; see turnFrame). Its direction follows the layout, so it turns toward the reading direction in either language. It is not the zero value because the crossfade was there first, and a turn is the busiest of the four on a screen of cards.

#### Touch, mouse and keyboard

The stage carries three invisible tap zones over the current card's front: the leading quarter steps back, the trailing quarter steps forward, and the middle flips the card when it has a back, the way story viewers work. A long press in the middle zooms. The zones are a pointer convenience over the buttons below, which do the same things, so the zones are hidden from assistive technology and every action has a named control.

A horizontal swipe on the stage steps too (core.OnSwipe): toward the leading edge for the next card, toward the trailing edge for the previous one, so the cards follow the finger in either layout direction. It sits on the stage rather than the tap-zone layer, so it also works while a card is flipped (stepping shows the next card's front, as every step does), and on iOS it hit-tests on the pictures, which always draw. A swipe that fires is not also a tap on the zone it crossed. The swipe claims only the horizontal axis, so a gallery inside a vertical scroll still scrolls the page, and a flipped card's back face still scrolls its own text.

While the card is flipped or zoomed in place, Escape (any host with a keyboard) and Android's system back put it back, the way a Drawer claims both while open. Neither is claimed otherwise.

#### State: owned by default, controlled on request

GalleryState is the current index and the flipped, zoomed and paused flags. By default the gallery keeps it itself, seeded from State on the first pass, so the shortest call above needs no state of its own. With Controlled set, State is read on every pass and every change is a request to OnChange, the shape of Wizard and SegmentedControl: that is what an app that deep-links to a card, or remembers the last one viewed, uses. OnChange is called in both modes, so an owned gallery can still be observed.

The two modes share one implementation: the hook is taken either way, and only which copy is read differs. The slot count is therefore the same in both modes, and a gallery can switch modes without shifting its caller's hooks.

Changes are clamped (an index outside Items lands on the nearest card), deduplicated (OnChange never hears a no-op), and moving to another card always shows its front.

#### Hooks

It takes two hook slots, the state and the autoplay timer (hooks.UseTimeoutWhile), both before any branch. So a Gallery must be rendered unconditionally on every pass: never inside core.If, a conditional or a For whose length varies. Back and any other View in Items is rendered only on some passes (and inside a card) and must be hook-free.

#### Looks

Look picks one of four styles. Two follow the app's theme, and two are fixed on purpose:

	theme (zero)  a card in the theme's Card fill, radius and shadow, with
	              the caption on an opaque strip in the same fill
	minimal       no frame or shadow: the picture with rounded corners and
	              the caption on the page's own background
	cinema        black stage, full-bleed picture, caption on a dark
	              translucent band; the card renders under core.DarkTheme
	polaroid      a white print with a mat and a soft shadow, inset in the
	              stage; the card renders under core.DefaultTheme

Cinema is dark in a light app and polaroid is light in a dark app: that is what the look means, and it is Lightbox's "dark on every target, in every theme" decision for cinema. To keep everything inside the card legible, including a Details list and a caller's Back view, the card is rendered under a whole bundled theme (core.WithTheme) rather than given a few literal ink colours. CardTheme replaces that theme for any look. The controls below the stage always follow the app's theme.

#### Zoom

Zoom picks what zooming the current card does. The zero value grows it in place: the stage animates from Height to ZoomedHeight, and the card drops its inset, corner radius and shadow, so the picture fills the stage edge to edge. GalleryZoomFullscreen opens the card's picture in a comps.Lightbox instead, letterboxed and uncropped, and GalleryZoomOff removes zooming. A zoom is a bigger box, not a magnification inside one box. core.Scale could magnify the picture in place, but core has no pinch or pan gesture to choose what is magnified, and a fixed zoom on the picture's centre would hide its edges with no way to reach them.

#### Learn more and Share

The action button is drawn for an item with an ActionURL, or for every item when OnAction is set. OnAction receives the item; with it nil, the ActionURL is opened with core.OpenURL.

The share button is drawn for an item with a ShareURL or ShareText, or for every item when OnShare is set. With OnShare nil, it opens the system share sheet (core.Share) with the share text (ShareText, or the Title when there is a ShareURL) and the ShareURL. Where no sheet can be shown, a desktop browser without the Web Share API for one, the same text is put on the clipboard and confirmed by a toast, CopyButton's behaviour. An app with its own share flow passes OnShare.

#### Accessibility

The root is a labelled group. Each card is a group named "3 of 12, Title" (Labels.Position formats the first part), and only the current card is in the accessibility tree: the others are AccessibilityHidden and Inert, as a shut Drawer is. The card title is a heading, at level 2 unless HeadingLevel says otherwise. The picture is named by its Alt and hidden without one, Avatar's rule.

Every glyph button has a spoken name. Details states its expansion (core.AccessibilityExpanded on the control that toggles it), the in-place Zoom and Autoplay state that they are on with core.AccessibilitySelected, and the fullscreen Zoom states that it opens a dialog. Each dot or thumbnail is a button named for its card, and the current one carries core.CurrentTrue. Autoplay always has a pause control, as WCAG 2.2.2 asks of content that moves by itself, and pauses while a card is flipped or zoomed. The "3 / 12" counter is a status region only when nothing is moving by itself; with autoplay running, it would speak on every tick.

#### Theme roles read

	Controls     as comps.Button; ghost for the tools, filled for the action
	Dots         Colors.Primary (current), Colors.Border (the rest)
	Counter      Typography.Caption, Colors.TextSecondary
	Thumbnails   Colors.Primary ring on the current one
	Card         per Look: Components.Card Background/BorderRadius/Shadow,
	             Colors.Surface, Colors.Background (in the card's theme)
	Caption      Typography.Subtitle bold, Caption and Body; TextPrimary,
	             TextSecondary (in the card's theme)
	Spacing      XS, SM and MD for gaps and insets

<small>[comps/gallery.go:252](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L252)</small>

#### func (Gallery) Render

```go
func (g Gallery) Render(ctx *core.Context) *core.Node
```

Render builds the tree drawn in the type doc.

<small>[comps/gallery.go:556](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L556)</small>

### type GalleryFlip

```go
type GalleryFlip string
```

GalleryFlip is how a Gallery card shows its back.

<small>[comps/gallery.go:435](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L435)</small>

```go
const (
	// GalleryFlipFade crossfades the two faces. It is the zero value.
	GalleryFlipFade GalleryFlip = ""
	// GalleryFlipRise slides the back up over the front from the bottom
	// edge.
	GalleryFlipRise GalleryFlip = "rise"
	// GalleryFlipNone swaps the faces with no motion.
	GalleryFlipNone GalleryFlip = "none"
	// GalleryFlipTurn turns the card over about its vertical centre line,
	// in perspective: the whole card, frame, corners and shadow included,
	// with the back coming round as the front goes away. See "Motion".
	GalleryFlipTurn GalleryFlip = "turn"
)
```

### type GalleryIndicator

```go
type GalleryIndicator string
```

GalleryIndicator is what a Gallery draws between its arrows.

<small>[comps/gallery.go:464](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L464)</small>

```go
const (
	// GalleryIndicatorAuto is dots for up to ten cards and a counter
	// beyond. It is the zero value.
	GalleryIndicatorAuto GalleryIndicator = ""
	// GalleryIndicatorDots is a tappable dot per card.
	GalleryIndicatorDots GalleryIndicator = "dots"
	// GalleryIndicatorCounter is "3 / 12".
	GalleryIndicatorCounter GalleryIndicator = "counter"
	// GalleryIndicatorThumbnails is a scrolling strip of tappable
	// thumbnails.
	GalleryIndicatorThumbnails GalleryIndicator = "thumbnails"
	// GalleryIndicatorNone draws nothing between the arrows.
	GalleryIndicatorNone GalleryIndicator = "none"
)
```

### type GalleryItem

```go
type GalleryItem struct {
	// Key identifies the card across passes. Empty uses its index, which is
	// right for a fixed list; set it when items are inserted or removed, so
	// a card keeps its node and its animation.
	Key string

	// Src is the picture's URL, drawn to fill the card (cropped, never
	// distorted).
	Src string

	// Alt describes the picture. Empty hides the picture from assistive
	// technology, and the title and description are what is read.
	Alt string

	// Title, Subtitle and Description are the caption on the front of the
	// card. Any of them may be empty; with all three empty, no caption
	// strip is drawn and the picture fills the card.
	Title       string
	Subtitle    string
	Description string

	// Details are label/value facts on the back of the card, drawn as a
	// comps.KeyValueList. A card with Details or a Back can be flipped; one
	// with neither cannot, and draws no Details button.
	Details []KeyValue

	// Back replaces Details as the back of the card, under its title and
	// description. It is rendered only on some passes, so it must be
	// hook-free.
	Back core.View

	// ActionLabel replaces Labels.Action for this card only.
	ActionLabel string

	// ActionURL is opened by the action button when Gallery.OnAction is
	// nil. Empty, with OnAction nil, draws no action button for this card.
	ActionURL string

	// ShareURL and ShareText are what is shared. With OnShare nil, the share
	// sheet gets ShareText (or Title) and ShareURL, and the clipboard fallback
	// gets the two joined.
	ShareURL  string
	ShareText string
}
```

GalleryItem is one card of a Gallery.

<small>[comps/gallery.go:346](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L346)</small>

### type GalleryLabels

```go
type GalleryLabels struct {
	// Gallery names the root group; "Gallery".
	Gallery string
	// Previous and Next name the arrows; "Previous", "Next".
	Previous, Next string
	// Details is the flip button's caption and name; "Details".
	Details string
	// Front names the button on a card's back that turns it back over;
	// "Show picture".
	Front string
	// Zoom is the zoom button's caption and name; "Zoom".
	Zoom string
	// Share is the share button's caption and name; "Share".
	Share string
	// Shared is the toast after the clipboard fallback; "Copied to clipboard".
	Shared string
	// Autoplay names the pause/play toggle; "Autoplay".
	Autoplay string
	// Action is the action button's caption; "Learn more".
	Action string
	// Empty is drawn on the stage when there are no Items; "Nothing to
	// show".
	Empty string
	// Position formats a card's place: "3 of 12" by default. index is
	// 0-based.
	Position func(index, count int) string
}
```

GalleryLabels are a Gallery's words. Every empty field takes the English default noted, so a localised app sets the ones it translates.

<small>[comps/gallery.go:500](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L500)</small>

### type GalleryLook

```go
type GalleryLook string
```

GalleryLook is a Gallery's visual style; see "Looks" on Gallery.

<small>[comps/gallery.go:405](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L405)</small>

```go
const (
	// GalleryLookTheme is a themed card. It is the zero value.
	GalleryLookTheme GalleryLook = ""
	// GalleryLookMinimal is the picture alone, rounded, with no frame.
	GalleryLookMinimal GalleryLook = "minimal"
	// GalleryLookCinema is a full-bleed picture on black in every theme.
	GalleryLookCinema GalleryLook = "cinema"
	// GalleryLookPolaroid is a white print with a mat in every theme.
	GalleryLookPolaroid GalleryLook = "polaroid"
)
```

### type GalleryMotion

```go
type GalleryMotion struct {
	// Transition is how cards change; the zero value slides.
	Transition GalleryTransition
	// Flip is how a card shows its back; the zero value crossfades.
	Flip GalleryFlip
	// DurationMs times a change of card; 0 means 320.
	DurationMs int
	// FlipDurationMs times a flip; 0 means 260.
	FlipDurationMs int
	// ZoomDurationMs times an in-place zoom; 0 means 240.
	ZoomDurationMs int
	// Easing is the curve every animation shares; empty is EaseInOut.
	Easing core.Easing
}
```

GalleryMotion configures a Gallery's animations. Every duration is in milliseconds: zero is the default noted, and negative snaps.

<small>[comps/gallery.go:483](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L483)</small>

### type GalleryState

```go
type GalleryState struct {
	// Index is the 0-based current card.
	Index int
	// Flipped shows the current card's back.
	Flipped bool
	// Zoomed zooms the current card; see Gallery.Zoom.
	Zoomed bool
	// Paused stops Autoplay.
	Paused bool
}
```

GalleryState is what a Gallery shows. It is comparable, so a caller can test two for equality, and OnChange is never called with an unchanged one.

<small>[comps/gallery.go:393](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L393)</small>

### type GalleryTransition

```go
type GalleryTransition string
```

GalleryTransition is how a Gallery moves between cards.

<small>[comps/gallery.go:419](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L419)</small>

```go
const (
	// GalleryTransitionSlide slides cards along the inline axis. It is the
	// zero value.
	GalleryTransitionSlide GalleryTransition = ""
	// GalleryTransitionFade crossfades cards in place.
	GalleryTransitionFade GalleryTransition = "fade"
	// GalleryTransitionDeck fans the following cards out behind the current
	// one and flies the current one off when it is left.
	GalleryTransitionDeck GalleryTransition = "deck"
	// GalleryTransitionNone swaps cards with no motion.
	GalleryTransitionNone GalleryTransition = "none"
)
```

### type GalleryZoom

```go
type GalleryZoom string
```

GalleryZoom is what zooming a Gallery card does; see "Zoom" on Gallery.

<small>[comps/gallery.go:452](https://github.com/rohanthewiz/grmob/blob/master/comps/gallery.go#L452)</small>

```go
const (
	// GalleryZoomExpand grows the card in place. It is the zero value.
	GalleryZoomExpand GalleryZoom = ""
	// GalleryZoomFullscreen opens the picture in a Lightbox.
	GalleryZoomFullscreen GalleryZoom = "fullscreen"
	// GalleryZoomOff removes zooming: no button and no long press.
	GalleryZoomOff GalleryZoom = "off"
)
```

### type MapHandoff

```go
type MapHandoff func(lat, lng float64, label string) string
```

MapHandoff turns a point and its name into a URL for core.OpenURL. See StaticMap.Handoff.

<small>[comps/static_map.go:349](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L349)</small>

### type MapPanel

```go
type MapPanel struct {
	// Pins are the points to show. An empty set renders Empty rather than a
	// map, because the alternative is a map of 0,0 — see FitRegion, which
	// refuses to answer for a set with nothing in it.
	Pins []MapPin

	// OnPinTap is called with the id of the pin the user tapped. Pins with an
	// empty id are drawn and never reported, which is core.Marker's own rule.
	OnPinTap func(id string)

	// OnMapTap is called with the coordinates of a tap that did not hit a pin.
	// The suppression is each host's; see core.OnMapTap.
	OnMapTap func(lat, lng float64)

	// Height sizes the map. "" means DefaultMapPanelHeight. Width is always
	// 100%: a map narrower than its column is a map with a gutter beside it,
	// and a caller who wants one wraps this in a box.
	Height string

	// Caption is a line under the map — a count, a legend, a note about what
	// is not on it. Empty draws nothing, including no padding.
	Caption string

	// Empty is what to render for a set with no pins in it. The zero value is
	// a generic EmptyState; a caller who knows what the reader was looking for
	// should say so, because "nothing to show" is the least useful sentence a
	// screen can end on.
	Empty EmptyState

	// Zoom overrides the fitted zoom level. 0 means "fit the pins", which is
	// what this widget is for; a value is for a caller who wants a fixed scale
	// and only the centring.
	Zoom float64

	// Style is applied last, to the outer column, so a caller can give the
	// panel a margin or a border without reaching inside it.
	Style []core.StyleProp
}
```

MapPanel is "where are these": a live map over a set of points, opened at a view that contains all of them.

	comps.MapPanel{
	    Pins: []comps.MapPin{
	        {ID: "hall", Lat: 38.7223, Lng: -9.1393, Title: "The hall"},
	        {ID: "annex", Lat: 38.7251, Lng: -9.1402, Title: "The annex"},
	    },
	    OnPinTap: func(id string) { open(id) },
	    Height:   "320px",
	}

#### What this adds to core.MapView, which is the whole of its case

One thing, and it is the thing every consumer of a set of points needs and would otherwise write itself: the \*opening region\*. core.MapView takes a Region and applies it only when it changes, which is correct and leaves the caller holding a question — what region shows all of my points? — whose answer is a bounding box, a projection correction and a logarithm. See FitRegion, which is that arithmetic and is exported for a caller who wants it without this widget.

Everything else here is arrangement a caller could write in ten lines and which is worth having in one place anyway: the pins as keyed children, the empty state for a set with nothing in it, and an optional caption.

#### What it deliberately does not add

No region state, no recentre control, no echo of OnRegionChange. The region is computed once from the pins and handed over, and where the reader takes the map from there is the reader's. An app that wants to follow the map reaches for core.MapView directly and holds the Region itself — which is the arrangement core.MapView's "The map is controlled, with the echo guard a drag needs" describes, and it is a different widget's job.

The pins changing DOES move the map: a new set is a new fitted region, which core.MapView applies because it changed. That is the right behaviour for the case this widget is for — the set is the subject — and it is the reason a caller whose pins update every few seconds wants core.MapView instead.

#### Tiles are somebody else's bandwidth

Inherited from core.MapView, and unchanged by this widget: two of the three hosts draw OpenStreetMap tiles from the project's own servers, under a usage policy. See that node's doc. Unlike StaticMap this needs no key from anyone, because each host's own engine draws the map — which is the odd asymmetry that the richer widget is the free one.

<small>[comps/map_panel.go:58](https://github.com/rohanthewiz/grmob/blob/master/comps/map_panel.go#L58)</small>

#### func (MapPanel) Render

```go
func (m MapPanel) Render(ctx *core.Context) *core.Node
```

<small>[comps/map_panel.go:313](https://github.com/rohanthewiz/grmob/blob/master/comps/map_panel.go#L313)</small>

### type MapPin

```go
type MapPin struct {
	// ID is what OnPinTap reports, and what the reconciler keys the marker by.
	// Empty is allowed — the single unnamed "you are here" pin — and is never
	// reported. See core.Marker.
	ID string
	// Lat and Lng are the point, in degrees.
	Lat, Lng float64
	// Title is the callout the platform shows when the pin is tapped. It is
	// not an accessibility label; a map's annotations are announced by each
	// platform's own map accessibility.
	Title string
}
```

MapPin is one point in a MapPanel: the data a core.Marker needs, as a value a caller can hold in a slice and sort.

A struct rather than four arguments for the reason StaticMapArea is one: a caller builds these in a loop from their own data, and a field added here is a field existing code ignores.

<small>[comps/map_panel.go:103](https://github.com/rohanthewiz/grmob/blob/master/comps/map_panel.go#L103)</small>

### type MessageBubble

```go
type MessageBubble struct {
	// Text is the message.
	Text string

	// Sender is drawn above the text of someone else's message. Leave it
	// empty in a one-to-one chat, where it says nothing. It is never drawn
	// on Mine.
	Sender string

	// Continued marks the second and later of a run of messages from the same
	// sender: the sender line is not drawn, because the bubble above already
	// says who, and it is still spoken, because a screen reader moving through
	// the transcript meets each message on its own. Emptying Sender instead
	// hides the line and the name both. comps.MessageThread sets it.
	Continued bool

	// Mine puts the bubble on the trailing side in the Primary fill.
	Mine bool

	// Time is drawn small under the text, at the trailing edge ("10:42").
	// The widget does not format times; pass what the screen should show.
	Time string

	// MineLabel stands in for the sender in the spoken name of the reader's
	// own message; empty gives "You".
	MineLabel string

	// Style is applied to the outer row — the placement, where a margin
	// between messages belongs — after its defaults.
	Style []core.StyleProp
}
```

MessageBubble is one message in a conversation: a rounded box of text held to one side of the row — the trailing side for the reader's own, the leading side for everyone else's — with an optional sender line above the text and a time under it.

	comps.MessageBubble{Text: "Já viste a nova versão?", Sender: "Ana", Time: "10:42"}
	comps.MessageBubble{Text: "Ainda não", Mine: true, Time: "10:43"}

	┌ Row  justify=start ───────────────────────────────────┐
	│ ┌ Column  Surface + hairline ─────┐                   │  theirs
	│ │ Ana                             │  bold caption     │
	│ │ Já viste a nova versão?         │                   │
	│ │                          10:42  │  caption, end     │
	│ └─────────────────────────────────┘                   │
	└───────────────────────────────────────────────────────┘
	┌ Row  justify=end ─────────────────────────────────────┐
	│                   ┌ Column  Primary ────────────────┐ │  mine
	│                   │ Ainda não                 10:43 │ │
	│                   └─────────────────────────────────┘ │
	└───────────────────────────────────────────────────────┘

#### The two sides' colours

Mine is the theme's Primary with the ink chosen by contrast against it (Variant.Ink), the fill every chat app gives the reader's own words. Theirs has no palette role to take: there is no muted container tone (Banner's doc has the long version of that gap), and inventing one is a theme decision a chat bubble should not force. So theirs is Surface with a Border hairline — Banner's answer to the same gap — which separates it from the page in every bundled theme without a colour anybody has to choose.

#### What it is not

  - \*\*Not a thread.\*\* comps.MessageThread is: a List of bubbles that opens at the newest and loads older ones as the reader scrolls up (core.StartAtEnd, core.OnStartReached). A caller can still lay bubbles out in its own Column, as examples/chat does, and the spacing between them is then the caller's too.

#### The tail

The bottom corner on the sender's side is nearly square (4 against 16): bottom-right on the reader's own messages, bottom-left on everyone else's. It is the shape every chat app uses to say whose a bubble is without a drawn point, and it costs nothing but a radius per corner (core.CornerRadii). Every bubble has it, not only the last of a run: a run is the caller's layout, and a bubble cannot see its neighbours. The corners are physical, so a right-to-left transcript that lines the reader's messages up on the left mirrors Mine itself.

#### Accessibility

The bubble is one stop named "Ana, Já viste a nova versão?, 10:42" — who, what, when — with its parts hidden, so a reader moving through a transcript hears each message whole rather than as three fragments. The reader's own messages are named with MineLabel ("You") in the sender's place, since no sender is drawn on them. Put the bubbles under a core.RoleLog container (examples/chat does) so new ones are announced.

#### Theme roles read

	Mine       Colors.Primary fill, ink by contrast (Variant.Ink)
	Theirs     Colors.Surface fill, ColorPalette.BorderColor hairline, TextPrimary ink
	Sender     Typography.Caption, bold
	Text       Typography.Body
	Time       Typography.Caption; TextSecondary on theirs, the ink on mine

<small>[comps/message_bubble.go:71](https://github.com/rohanthewiz/grmob/blob/master/comps/message_bubble.go#L71)</small>

#### func (MessageBubble) Render

```go
func (m MessageBubble) Render(ctx *core.Context) *core.Node
```

<small>[comps/message_bubble.go:111](https://github.com/rohanthewiz/grmob/blob/master/comps/message_bubble.go#L111)</small>

### type MessageThread

```go
type MessageThread struct {
	Messages []ThreadMessage

	// OnLoadOlder asks for the page before the first message. Nil means
	// there is none, and the caption line says so.
	OnLoadOlder func()

	// Loading shows "Loading older messages…" in the caption line.
	Loading bool

	// Height is the thread's viewport; a List needs a bounded height to
	// scroll. Empty gives "360px".
	Height string

	// LoadingText and StartText replace the caption line's two captions.
	LoadingText string
	StartText   string

	// MineLabel is passed to each bubble; see MessageBubble.MineLabel.
	MineLabel string

	// Style is applied to the List (the scrolling box, not the caption
	// line above it) after its defaults.
	Style []core.StyleProp
}
```

MessageThread is a conversation: MessageBubbles in a List that opens on the newest message, loads older ones as the reader scrolls back to the top, and keeps the reader's place while they land.

	comps.MessageThread{
	    Messages:    thread.Get(),           // oldest first
	    OnLoadOlder: loadOlder,              // nil once there is nothing older
	    Loading:     fetching.Get(),
	}

	  "Loading older messages…" | the start caption | (blank)   ← one line,
	┌ List  Height, StartAtEnd, OnStartReached, RoleLog ─────┐     always there
	│  Ana     Já viste a nova versão?                        │
	│          Ainda não                            (mine)    │
	│  Ana     Saiu ontem                                     │
	│          (Continued: the sender line not drawn)         │
	└─────────────────────────────────────────────────────────┘
	                                              opens here ▲

#### What the hosts do, and what this does

Opening at the end, reporting the top, and keeping the reader's place on a prepend are the host's (core.StartAtEnd and core.OnStartReached, whose doc has the per-host table). What is here is the transcript:

  - Each bubble is Keyed by its message's Key, which is what the hosts' place-keeping reads. Without keys every prepend would look, to every host, like new text in every row.
  - A run of messages from one sender draws the sender once (MessageBubble.Continued), and still speaks it on each.
  - The loading and start captions are a line above the List, not a row in it. As a row it broke both halves of the top edge. The guard counts rows, and a loading row that came and went reopened it mid-fetch. And every host keeps the reader's place by the first visible row, which at the top was the caption row, still first after the prepend: the reader stayed at the top, looking at the older page, and the edge fired for the page before that, and so on to the beginning. Outside the List, the first row is always a message. The line is there when it is blank too, so the box does not move when the caption appears.
  - The list is a core.RoleLog, the role for a transcript: what arrives is announced, and what came before stays in order (see examples/chat).

#### Loading

OnLoadOlder runs when the reader reaches the top, once per row count. The caller fetches, sets Loading while it does, and prepends what came back. A fetch that returns nothing leaves the count unchanged and the guard shut, so a thread at its true beginning is not asked again; set OnLoadOlder to nil then, and the caption line says the conversation starts here.

<small>[comps/message_thread.go:69](https://github.com/rohanthewiz/grmob/blob/master/comps/message_thread.go#L69)</small>

#### func (MessageThread) Render

```go
func (m MessageThread) Render(ctx *core.Context) *core.Node
```

<small>[comps/message_thread.go:95](https://github.com/rohanthewiz/grmob/blob/master/comps/message_thread.go#L95)</small>

### type Poll

```go
type Poll struct {
	// Question is drawn above the options and names the group.
	Question string

	// Options are drawn in order. Order is the caller's and does not change
	// with the votes: results sorted by share would move the reader's own
	// choice away from where they tapped it.
	Options []PollOption

	// OnVote receives the index of the tapped option. Nil reports
	// ConcernPollInert while the poll is asking.
	OnVote func(index int)

	// ShowResults draws the results even though no option is Mine.
	ShowResults bool

	// Disabled keeps the poll asking and draws its buttons inert: a poll the
	// reader may see and not answer.
	Disabled bool

	// ChoiceLabel is appended to the spoken name of the reader's choice;
	// empty gives "your choice".
	ChoiceLabel string

	// Style is applied to the outer column after the widget's own props.
	Style []core.StyleProp
}
```

Poll is a question whose options turn into labelled result bars once the reader has voted: the poll in a chat, the quick survey at the end of an article.

	comps.Poll{
	    Question: "Tabs or spaces?",
	    Options: []comps.PollOption{
	        {Label: "Tabs", Votes: 5, Mine: true},
	        {Label: "Spaces", Votes: 3},
	    },
	    OnVote: func(i int) { castVote(pollID, i) },
	}

	asking                               showing results
	┌ Column  role=group  label=Q ───┐   ┌ Column  role=group  label=Q ───┐
	│ Tabs or spaces?                │   │ Tabs or spaces?                │
	│ ┌────────────────────────────┐ │   │ Tabs ✓                    63%  │
	│ │           Tabs             │ │   │ ████████████░░░░░░░           │
	│ └────────────────────────────┘ │   │ Spaces                    37%  │
	│ ┌────────────────────────────┐ │   │ ███████░░░░░░░░░░░░           │
	│ │          Spaces            │ │   │ 8 votes                        │
	│ └────────────────────────────┘ │   └────────────────────────────────┘
	└────────────────────────────────┘

#### Who holds the vote

The caller does, for ReactionBar's reason: a poll's counts are server state that other people change, so the widget holds none of it. OnVote reports the tapped index, and the poll keeps asking until the caller's data comes back with an option marked Mine.

The plan sketched the choice as \`Voted int\`, an index with -1 for "not yet". It is PollOption.Mine instead, because Go's zero value for that int is 0, and a Poll written without the field would have opened already voted for its first option, silently, with its buttons gone. A bool per option has the right zero, and it is the shape ReactionBar's Reaction.Mine already has, so the two chat widgets read the same way.

#### Percentages that sum to 100

Three options with a vote each round to 33 + 33 + 33, and a poll whose results add up to 99% looks broken to exactly the reader who checks. The shares are apportioned by the largest-remainder method (pollPercents), so they always total 100 when there is at least one vote. With none, every bar is empty and every share reads 0%: there is nothing to apportion, and inventing an even split would report votes nobody cast.

The bars are drawn from the true fractions, not from the rounded shares, so a bar's length never jumps by a rounding step.

#### Asking: outlined buttons, not ghost

The plan sketched ghost buttons. A ghost button is a bare label, and a column of bare labels under a question reads as a list of text, not as things to tap — Stepper's doc records the same finding for its − and +. So the options are full-width EmphasisOutlined buttons.

#### ShowResults

ShowResults draws the bars without a vote from the reader: a closed poll, or an author looking at their own. There is then nothing to tap, so a nil OnVote is not a concern in that state.

#### Accessibility

The poll is a RoleGroup named by Question, and the question is drawn as a RoleHeading inside it. While asking, each option is a plain button. In the results each option is one stop named in full — "Tabs, 63 percent, 5 votes, your choice" — with its text, its bar and its check hidden beneath it, so a reader hears each result whole, as MessageBubble does for a message. The bar is left unnamed for that reason: a named ProgressBar would announce the same number a second time.

#### Theme roles read

	Question      Typography.Subtitle, in Colors.TextPrimary
	Option text   Typography.Body; the reader's choice bold, in
	              Colors.PrimaryInkColor()
	Share, total  Typography.Caption, Colors.TextSecondary
	Bars          comps.ProgressBar: Colors.Primary on Colors.Surface
	Buttons       comps.Button outlined

<small>[comps/poll.go:109](https://github.com/rohanthewiz/grmob/blob/master/comps/poll.go#L109)</small>

#### func (Poll) Render

```go
func (p Poll) Render(ctx *core.Context) *core.Node
```

Render draws the question over either the buttons or the results. It takes no hook slot.

<small>[comps/poll.go:194](https://github.com/rohanthewiz/grmob/blob/master/comps/poll.go#L194)</small>

### type PollOption

```go
type PollOption struct {
	// Label is the answer as drawn and spoken.
	Label string

	// Votes is how many people chose it, the reader included.
	Votes int

	// Mine marks the reader's own choice. Any option with Mine set turns the
	// poll from asking to showing results. See Poll, "Who holds the vote".
	Mine bool
}
```

PollOption is one answer and its tally.

<small>[comps/poll.go:16](https://github.com/rohanthewiz/grmob/blob/master/comps/poll.go#L16)</small>

### type QRCode

```go
type QRCode struct {
	// Data is encoded in byte mode, so any string is legal — the only input
	// that cannot be drawn is one too long for a version-40 symbol (2953
	// bytes at ECLow, 1273 at ECHigh).
	Data string

	// Size is the box's side in px, quiet zone included; 0 means 160.
	Size float64

	// Level is the error-correction level; the zero value is ECMedium.
	Level ECLevel

	// Quiet is the light margin in modules; 0 means the specification's four.
	// A negative Quiet draws none, for a caller who is supplying the margin
	// from the surrounding layout instead.
	Quiet int

	// Label names the code to assistive tech; empty says "QR code".
	Label string

	// Style is applied last, to the canvas.
	Style []core.StyleProp
}
```

QRCode draws its Data as a QR Code: a core.Canvas of module rectangles, encoded in Go, with no image file, no network round trip and no dependency outside this module.

	comps.QRCode{Data: "cats://pair?t=9f2c1a", Label: "Pairing code"}

#### What is drawn

Two shapes and no more: one light rectangle covering the whole box, and one path holding every dark module. The modules go in a single path rather than a Shape each for two reasons. A version-10 symbol has some three thousand modules, and three thousand child nodes is a reconciler's worst case for a drawing that is either identical between passes or wholly different. And a single path is filled once, so adjacent modules have no seam between them — separate shapes would be antialiased against each other and leave hairlines that a decoder's binarizer can read as light.

Within a row, consecutive dark modules are merged into one rectangle, which costs one comparison per module and typically halves the path.

	██ ██████ ██      one row, four runs
	└┘ └────┘ └┘      four rectangles, not eight

#### Size, and where the quiet zone comes from

Size is the side of the whole box in px, the quiet zone included. The symbol itself is therefore Size × n/(n+2·Quiet) across, where n is the version's module count — a 160px box at the default quiet zone of 4 gives a 29-module version-3 symbol about 125px of picture and 17px of margin.

Putting the margin inside the box rather than outside it is what makes the widget's footprint predictable: a caller lays out a 160px square and gets one, whatever the data does to the version.

#### Colour is not themed, and that is deliberate

A QR Code is read by a camera, not by a person, and every decoder's binarizer assumes dark modules on a light field. Painting one in a dark theme's colours — light ink on a dark surface — produces a symbol that many readers simply will not see, and the ones that do invert are the exception.

So the widget draws dark-on-light always. It uses the theme's own ink and surface when those \*are\* dark-on-light with room to spare, so that a light theme's code sits in the page rather than on a hard white patch; otherwise it falls back to black on white, which in a dark theme means a white square — the same thing every banking and payment app shows, for the same reason.

There is no Foreground or Background field. Every colour a caller could pass is either the pair already chosen or a worse one, and an unscannable QR code fails silently: it looks exactly like a working one.

#### Cost

Encoding runs on every render pass: choosing a version, laying out the blocks, and then scoring all eight data masks to pick one. For a link-sized payload that is around 0.2 ms on a current phone-class core, which is under a hundredth of a frame and not worth caching for a screen that shows a code and waits.

A code that sits in a tree re-rendering every frame — an animation, or a list being scrolled — is a different matter, and the lever is core.Cached, which QRCode is a fit for: it holds no hooks and registers no callbacks.

	core.Cached(comps.QRCode{Data: link, Label: "Pairing code"})

#### Accessibility

One image element, named by Label ("QR code" when empty). The data is never spoken: a reader announcing a 300-character URL one character at a time helps nobody, and a person who needs the link needs it as a link. Give the code a Label that says what scanning it will do, and put the underlying action on screen as well where you can.

<small>[comps/qr_code.go:138](https://github.com/rohanthewiz/grmob/blob/master/comps/qr_code.go#L138)</small>

#### func (QRCode) Render

```go
func (q QRCode) Render(ctx *core.Context) *core.Node
```

<small>[comps/qr_code.go:162](https://github.com/rohanthewiz/grmob/blob/master/comps/qr_code.go#L162)</small>

### type Reaction

```go
type Reaction struct {
	// Emoji is drawn on the chip and handed back to OnToggle ("👍").
	Emoji string

	// Count is how many people reacted with it, the reader included.
	Count int

	// Mine reports that the reader is one of them. It draws the chip
	// selected.
	Mine bool

	// Label is the emoji's spoken name ("thumbs up"). No host names an emoji
	// reliably — the same glyph is "thumbs up sign", "like" or silence
	// depending on the platform and its voice — and Go carries no table of
	// them, so the caller, who chose the emoji, says what it is called. Empty
	// falls back to the emoji itself, which is whatever the platform makes
	// of it.
	Label string
}
```

Reaction is one emoji's tally under a message.

<small>[comps/reaction_bar.go:15](https://github.com/rohanthewiz/grmob/blob/master/comps/reaction_bar.go#L15)</small>

### type ReactionBar

```go
type ReactionBar struct {
	// Reactions are drawn in order. Order is the caller's: most apps keep
	// first-used first, so a chip does not move when its count changes.
	Reactions []Reaction

	// OnToggle receives the tapped chip's Emoji. Whether that adds or removes
	// the reader's reaction is the caller's to decide from its own state.
	// Nil reports ConcernReactionBarInert unless Disabled.
	OnToggle func(emoji string)

	// Trailing is drawn after the last chip: the slot for an "add reaction"
	// chip of the caller's own. It is drawn even when no reaction is, since
	// an empty bar with a "+" is how a first reaction gets added.
	Trailing core.View

	// GroupLabel is the strip's spoken name; empty gives "Reactions".
	GroupLabel string

	// Disabled draws the chips inert: a locked thread, a reader without
	// permission to react.
	Disabled bool

	// Style is applied to the strip after the widget's own props.
	Style []core.StyleProp
}
```

ReactionBar is the row of emoji chips under a chat message: each chip an emoji and its count, the reader's own drawn selected, a tap toggling the reader's reaction.

	comps.ReactionBar{
	    Reactions: []comps.Reaction{
	        {Emoji: "👍", Count: 3, Mine: true, Label: "thumbs up"},
	        {Emoji: "🎉", Count: 1, Label: "party popper"},
	    },
	    OnToggle: func(emoji string) { toggleReaction(msgID, emoji) },
	}

	┌ ChipStrip  role=group  label="Reactions" ─┐
	│  (👍 3)   ( 🎉 1 )                         │
	│   ▲ Mine: the selected chip               │
	└───────────────────────────────────────────┘

#### The caller holds the counts

The widget is stateless, like Stepper: it draws Reactions and reports a tap through OnToggle, and the caller decides what the tap did. A reaction is server state — other people change the same count — so a count bumped locally on tap would be a second source of truth that disagrees with the first the moment the server answers. A caller who wants the optimistic bump does it in its own state, where it can also undo it. This is AudioPlayer's reasoning pointing the other way: that widget holds its position because nobody else can move it, and this one holds nothing because everybody else can.

#### It is a ChipStrip, and adds only the vocabulary

Each reaction becomes a comps.Chip (Label "👍 3", Selected from Mine) in a wrapping comps.ChipStrip, so the look, the 3:1 control ring and the selected state's announcement are Chip's and stay in step with every other chip in an app. What this type adds is the spoken name, the zero-count rule and OnToggle's single callback in place of a closure per chip.

#### A count of zero

A reaction nobody holds is not drawn: a caller can pass its whole emoji table and see only the ones in use. The exception is Count 0 with Mine set. That is a caller's bug (the reader is one of nobody), and it is drawn rather than hidden, because a chip reading "👍 0" is a bug somebody will see and fix, and a missing chip is one nobody will.

A bar with nothing to draw renders as Display none rather than as an empty row, so it takes no gap in the column under its message.

#### What it is not

  - \*\*Not an emoji picker.\*\* Adding a reaction that is not yet on the bar needs a grid of emoji in an anchored popover, and the popover is blocked on a renderer (layout measurement). Trailing is the slot for a caller's own "+" chip, which can open a comps.Dialog.

#### Accessibility

The strip is a RoleGroup named GroupLabel ("Reactions"). Each chip is a button named in full — "thumbs up, 3 reactions" — with the reader's own stated as the chip's selected state (core.AccessibilitySelected, from Chip), not as words in the name: a name is meant to be stable, and a toggle should be announced as a state change. See Chip's AccessibilityLabel for the long version.

#### Theme roles read

None of its own; see comps.Chip and comps.ChipStrip.

<small>[comps/reaction_bar.go:102](https://github.com/rohanthewiz/grmob/blob/master/comps/reaction_bar.go#L102)</small>

#### func (ReactionBar) Render

```go
func (rb ReactionBar) Render(ctx *core.Context) *core.Node
```

Render builds the ChipStrip. It takes no hook slot, so a bar may be rendered conditionally.

<small>[comps/reaction_bar.go:140](https://github.com/rohanthewiz/grmob/blob/master/comps/reaction_bar.go#L140)</small>

### type StatTile

```go
type StatTile struct {
	// Label is what the figure measures. Value is the figure itself,
	// pre-formatted — the widget does no number formatting, because currency,
	// grouping and locale are the caller's, not a layout widget's.
	Label string
	Value string

	// Delta is the movement line under the value: "+18 vs last week", "−3%",
	// "unchanged". Empty renders nothing.
	Delta string

	// DeltaVariant colors the delta with a semantic role. The zero value is
	// the theme's secondary ink — neutral, saying nothing about whether the
	// movement is good. See the type comment for why this one field departs
	// from the package's usual reading of VariantDefault.
	//
	// The same contrast caveat applies here as to an outlined or ghost
	// Button, and for the same reason: the role color is laid on a backdrop
	// the widget cannot see, so the theme's own numbers are what you get.
	// Against each theme's Background, Success is 2.22:1 under DefaultTheme
	// and Warning 2.20:1 — well under the 4.5:1 body-text floor, i.e. a delta
	// that is decoration rather than text. Under MaterialTheme the same two
	// are 5.13:1 and 3.08:1. So on the default palette a colored delta needs
	// to be reinforcement for wording that already says it ("+18, best week
	// this term"), never the only place the direction appears; a caller who
	// needs the color itself to be legible wants a Badge, which owns its fill
	// and picks its ink by contrast.
	DeltaVariant Variant

	// Fill makes the tile take an equal share of a row rather than hugging
	// its content, which is what a row of two or three tiles wants.
	//
	// It sets FlexGrow *and* a zero FlexBasis, which looks like belt and
	// braces and is actually what makes the four targets agree. Compose's
	// Modifier.weight and SwiftUI's equivalent divide the whole axis by
	// weight, so equal grows are already equal widths there; CSS flex-grow
	// divides only the *leftover* space, so on the web a tile with a longer
	// value would come out wider. Zeroing the basis is what makes CSS
	// distribute the whole axis too. The natives ignore FlexBasis, so the one
	// prop that is inert on two targets is precisely the one that converges
	// the other two.
	Fill bool

	// OnTap makes the whole tile a target — a KPI that opens the report
	// behind it. Wired only when non-nil, so a presentational tile registers
	// no callback.
	OnTap func()

	// AccessibilityLabel names the tile as one thing, which is usually what
	// you want: a reader moving through three tiles should hear "Attendance,
	// 412, up 18 from last week", not six fragments. Nothing is synthesized
	// when it is empty — the three lines are then announced separately, which
	// is correct but wordier.
	AccessibilityLabel string
	AccessibilityHint  string

	// Style is applied after the widget's own defaults.
	Style []core.StyleProp
}
```

StatTile is one figure with its name and, optionally, its movement — the unit a dashboard, a profile header, or an account summary is made of.

	core.Row(core.Gap(12),
	    comps.StatTile{Label: "Attendance", Value: "412", Fill: true,
	        Delta: "+18 vs last week", DeltaVariant: comps.VariantSuccess},
	    comps.StatTile{Label: "Giving", Value: "MZN 42,750", Fill: true},
	)

#### It has no frame, deliberately

"Tile" names the content, not a card. The widget renders a text stack and paints nothing: no background, no border, no padding of its own. That is what lets the two common arrangements both be composition rather than configuration — three tiles inside one core.Card, or three tiles each in their own — instead of a Framed bool that is wrong half the time. The fintech example's balance block was already exactly this shape inside a card; it is the card that was doing the framing, and it still is.

#### Order: label, then figure

The label sits above the value. In a row of tiles that keeps the labels on one line at the top and the figures on another below them, which survives labels of different lengths; the other order ("412" over "Attendance") makes the figures ragged the moment one label wraps to two lines. For a centered arrangement, pass core.AlignItemsProp(core.AlignItemsCenter) in Style — each line then shrinks to its content and centers.

#### The delta's zero value is neutral, not Primary

Everywhere else in this package VariantDefault resolves to the theme's Primary — that is what Badge and Button do, and what makes their zero value a no-op. Here it resolves to the secondary text ink instead, and the reason is that a delta is a measurement rather than a status. Whether a number going up is good is entirely the caller's domain: attendance up is success, expenses up is not, and latency up is an incident. A widget that guessed — by coloring on the sign, or by defaulting to the brand color as if any movement were noteworthy — would be confidently wrong on half the tiles a real screen carries. So the default says nothing, and a caller who knows what the movement means says it with DeltaVariant.

<small>[comps/stat_tile.go:45](https://github.com/rohanthewiz/grmob/blob/master/comps/stat_tile.go#L45)</small>

#### func (StatTile) Render

```go
func (s StatTile) Render(ctx *core.Context) *core.Node
```

<small>[comps/stat_tile.go:105](https://github.com/rohanthewiz/grmob/blob/master/comps/stat_tile.go#L105)</small>

### type StaticMap

```go
type StaticMap struct {
	// Lat and Lng are the point to show, in degrees.
	//
	// Latitude is clamped to the Web Mercator limit (±85.0511°) rather than to
	// ±90: every tile provider here projects with Mercator, where the poles
	// are at infinity, and a request past the limit comes back as an error
	// image rather than as a view of the Arctic. Longitude wraps instead of
	// clamping, because longitude is a circle — 190° is 170°W, and clamping it
	// to 180 would move the point rather than name it.
	Lat, Lng float64

	// Zoom is the slippy-tile zoom level both providers share: 0 is the whole
	// world, 19 is a building. 0 means DefaultMapZoom (street level), which is
	// the scale "where is this" is asking at.
	//
	// Zero cannot mean "the whole world" here, and that is the one place this
	// widget spends a legitimate value on a default. A world map centred on a
	// church is a picture of the Atlantic; a caller who genuinely wants zoom 0
	// has a provider of their own to ask.
	Zoom int

	// Width and Height are the image's size in px. 0 means
	// DefaultMapWidth/DefaultMapHeight, a card-width landscape panel.
	//
	// Both are clamped to MaxMapDimension, which is the smaller of what the
	// two bundled providers will serve. A request past it is refused by the
	// server, and a refusal arrives as a broken image with no error anywhere —
	// so the clamp is what turns "nothing rendered and nobody knows why" into
	// "a slightly smaller map than you asked for".
	Width, Height int

	// Scale is the device pixel ratio to ask the provider for: 1, 2 or 3.
	// 0 means DefaultMapScale, which is 1x.
	//
	// It changes the image, never the box: a Scale of 2 leaves the widget
	// exactly Width by Height logical pixels on screen and asks for four
	// times as many actual pixels to fill them. Clamped to MaxMapScale and
	// then spent, or ignored, by the provider — see "Device pixel ratio" on
	// the type for both halves of that.
	Scale int

	// Marker draws a pin at the point. Off by default: a map whose centre *is*
	// the subject does not always need one, and a single pin in the middle of
	// a small image can hide the very corner a reader is looking at.
	Marker bool

	// Label is what the place is called — "Lisbon Baptist Church", "The
	// rehearsal hall". It is the spoken name of the image, and it is handed to
	// the Handoff func, which may or may not have anywhere to put it: neither
	// built-in hand-off does (see GoogleMapsHandoff), and a platform-specific
	// one a caller writes can.
	//
	// Empty falls back to the coordinates, which is honest and reads badly —
	// "Map at 38.7223, -9.1393". Worth setting for that reason alone.
	Label string

	// Provider builds the image URL. Required: nil renders no image at all
	// and reports ConcernNoMapProvider in debug mode. See "The image is a
	// network fetch, and the provider is required" on the type for why this
	// stopped having a default.
	Provider StaticMapProvider

	// Handoff builds the URL a tap opens. nil means GoogleMapsHandoff.
	//
	// Setting it to a func that returns "" is how a caller says *no hand-off*:
	// core.OpenURL drops an empty URL, and this widget reads the same answer
	// one step earlier and renders a picture with no link role and no
	// callback, rather than a control that does nothing when tapped.
	Handoff MapHandoff

	// OnTap replaces the hand-off entirely — a caller who wants to push their
	// own map screen, open a sheet of directions, or log the tap first.
	//
	// It takes precedence over Handoff, and it does not compose with it: a
	// widget that both called back and opened an external app would leave the
	// caller no way to express either one alone. An OnTap that wants the
	// hand-off too can ask for it: core.OpenURL(comps.GoogleMapsHandoff(
	// lat, lng, label)).
	OnTap func()

	// Style is applied last, to the outer box, so a caller can give the map a
	// margin, a radius or a border without reaching inside it.
	Style []core.StyleProp

	// AccessibilityLabel overrides the spoken name. AccessibilityHint
	// overrides the "opens in your maps app" description a tappable map
	// carries; it is ignored when there is nothing to tap.
	AccessibilityLabel string
	AccessibilityHint  string
}
```

StaticMap is "where is this": a map image of one point, which hands off to the platform's own maps app when it is tapped.

	comps.StaticMap{
	    Lat: 38.7223, Lng: -9.1393,
	    Label:  "Lisbon Baptist Church",
	    Marker: true,
	}

	┌─────────────────────────┐
	│                         │   a core.Image of a rendered map,
	│           📍            │   fetched from a tile provider
	│                         │
	└─────────────────────────┘
	        tap ──▶ core.OpenURL ──▶ Google Maps / Apple Maps / a browser

#### Why an image and a hand-off rather than a map view

Because this answers the question an app actually asks. "Where is the church", "where is this event" wants a picture that says \*there\*, and then the user wants directions — which is a thing the platform's maps app does better than any embedded view could, with the user's own saved home address, their transport preferences and their downloaded tiles.

It is also the version that exists today on all four targets with no renderer work at all: a core.Image the reconciler already knows how to patch and a core.OpenURL the three hosts already hand to the system. A live panning, zooming map is a node type (MapKit, osmdroid, Leaflet — three host implementations and a marker protocol), which is a much larger feature and is the thing to build when an app needs to \*interact\* with a map rather than point at one.

#### The image is a network fetch, and the provider is required

Nothing here draws a map. The widget builds a URL and hands it to core.Image, so what arrives is whatever the provider serves — which makes the provider a decision an app has to own:

	GoogleStaticMap(key)  a paid API with an availability promise, and the
	                      only bundled provider whose host resolves.
	a func of your own    StaticMapProvider is one function; a provider this
	                      package has never heard of is five lines.
	OSMStaticMap          deprecated, and dead. See that function.

There is no default, and there used to be. OSMStaticMap was it, on the argument that a widget nobody can render without first buying something is a widget nobody evaluates — which was the right argument for as long as there was a keyless service to point at. There is not one now: every static-map service the OpenStreetMap wiki still lists takes a key, and the two keyless entries on that page are a web form and an HTML-embed generator, neither of which is a URL an image node can fetch.

So a StaticMap with no Provider renders its frame and no image, exactly as GoogleStaticMap("") does, and records ConcernNoMapProvider in debug mode. A build that has not chosen should look unfinished and say so, rather than draw a map of a host it cannot reach.

#### Why this cannot just draw the tiles itself

The obvious escape is to stop asking for a rendered image and compose one out of the raster tiles this repository already uses — tile.openstreetmap.org is keyless, alive, and is what core.MapView draws through on all three hosts. It is not available here. A tile grid centred on an arbitrary point needs its tiles placed at pixel offsets inside a clipped box, which is absolute positioning, and absolute positioning is the one Style.Position value with no Compose analog (see GrMobStyle.kt, which says so). A widget that laid out correctly on web and iOS and drifted on Android is worse than one that asks for a key.

#### Device pixel ratio

Width and Height are \*logical\* pixels: they set the size of the box on the screen. Scale is how many device pixels the provider should put inside each of them. Two numbers because they answer two questions — how big is this, and how sharp is it — and until Scale existed one number answered both: a 320px request stretched across a 2x phone's 640 real pixels, which arrives visibly soft and could not be said otherwise from the call site.

	Width: 320, Scale: 2    a 320-logical-px box holding a 640px image

Nothing reads the ratio off the device, because nothing in this framework knows it: there is no host event that reports screen metrics, on any of the three renderers. A caller who has the number states it; a caller who says nothing is choosing 1x, which is what every caller got before the field existed.

Whether the number can be spent is the provider's business. Google's API has a scale parameter that doubles the raster without touching the cartography; a provider with no such parameter ignores the field, which is why this is a StaticMapArea value rather than a multiply applied to Width before the provider sees it. The multiply would be wrong twice over: asking a map service for twice the pixels at the same zoom returns twice as much \*map\*, and asking at zoom+1 returns the same ground drawn for a deeper zoom, whose labels then land at half the physical size they were drawn for.

#### Narrower than the request

The box is Width logical pixels wide only while its parent has that much room. It carries MaxWidth("100%"), which wins over a wider Width on all four targets, so in a narrower column it takes the column's width and keeps its Height. On SwiftUI that took a flexible Width frame under a percentage cap (grMobDimension's relativeCap): the rigid frame it had drew the full 320pt from the column's leading edge, 13pt past lesson 4.11's column on a 402pt iPhone, until the simulator was measured. The image fills it (ContentModeFill), so the map loses an even sliver from each side, and the point, which is the image's centre, stays in the middle. The default 320px used to spill past a 390pt phone's lesson column (296pt wide) by 24pt. The request is unchanged: the provider is still asked for Width by Height, because the column's width is not known when the URL is built.

A caller's Style comes after, so a caller who wants the old fixed box states MaxWidth("none").

#### The hand-off is one URL for three platforms

Each platform has a scheme of its own — \`geo:\` on Android, \`maps://\` on iOS — and nothing in this framework knows which platform it is running on (deliberately: see core.OpenURL, which promises only the part that is portable). So the default Handoff is an https URL that all three resolve, and that on both phones reaches the installed maps app rather than a browser tab.

An app that does know its platform can say so in one line — \`Handoff: func(lat, lng float64, label string) string { return "geo:..." }\` — and an app that would rather not leave for Google has OpenStreetMapHandoff, which opens a browser everywhere.

#### Accessibility

A map image read by a screen reader is a rectangle with nothing in it: the meaning is in the arrangement, which is exactly the case core.RoleImg exists for (see its doc, and comps.Compass, which made the same argument about a compass rose). So the widget announces once and hides the image inside it.

When it is tappable the role is core.RoleLink rather than RoleButton, and the distinction is the one core.RoleLink's doc draws: a button does something here and a link goes somewhere else. Tapping this leaves the app entirely, which is as far as "somewhere else" goes, and a reader deciding whether to follow it deserves to know that before they do.

#### Zero is a place

Lat 0, Lng 0 is the Gulf of Guinea, and this widget draws it. There is no "unset" coordinate to detect — a float64 pair has no third state — so a caller whose location has not loaded yet must not render the widget at all, exactly as they would not render an EmptyState's action with no handler. comps.Skeleton is the placeholder for that gap.

<small>[comps/static_map.go:160](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L160)</small>

#### func (StaticMap) Area

```go
func (m StaticMap) Area() StaticMapArea
```

Area resolves the caller's fields into the view a provider is handed: the defaults applied, the size clamped, the latitude clamped and the longitude wrapped. Everything downstream reads this rather than the struct, so there is one statement of what a zero means.

Exported because the answer is worth asking for from outside. A caller who wants to know what URL this widget will request — to log it, to pre-warm a cache, to show it in a tutorial — can ask the provider about this rather than re-deriving the defaults, which is the one way to get a second answer that disagrees.

<small>[comps/static_map.go:496](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L496)</small>

#### func (StaticMap) Render

```go
func (m StaticMap) Render(ctx *core.Context) *core.Node
```

<small>[comps/static_map.go:601](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L601)</small>

### type StaticMapArea

```go
type StaticMapArea struct {
	Lat, Lng      float64
	Zoom          int
	Width, Height int

	// Scale is the device pixel ratio asked for, already defaulted and
	// clamped. Width and Height stay logical: a provider that honours Scale
	// returns Width*Scale actual pixels for the same map, and a provider that
	// cannot honour it returns Width by Height and is not wrong to. See
	// "Device pixel ratio" on StaticMap.
	Scale int

	Marker bool
}
```

StaticMapArea is the view a provider is asked to render: the point, the scale, the pixel size, and whether to pin it.

A struct rather than five arguments because a provider is a function a caller writes, and a signature that grows is a signature that breaks every one of them. A field added here is a field an existing provider ignores.

The values arrive already defaulted and already clamped — a provider never sees a zero Zoom, a 4000px Width or a latitude off the end of Mercator — so every provider is spared the same four lines and none of them can disagree about what a zero means.

<small>[comps/static_map.go:316](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L316)</small>

### type StaticMapProvider

```go
type StaticMapProvider func(StaticMapArea) string
```

StaticMapProvider turns a view into an image URL. See StaticMap.Provider.

<small>[comps/static_map.go:339](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L339)</small>

#### func GoogleStaticMap

```go
func GoogleStaticMap(key string) StaticMapProvider
```

GoogleStaticMap renders through the Google Static Maps API with the given key, which the caller has obtained and is billed for.

A constructor rather than a bare provider because the key is the caller's: it is configuration, it differs per build, and a provider that read it out of a package variable would be a second place for a deployment to be wrong.

An empty key yields a provider that returns "", which renders the widget as a box with no image in it rather than as a map of Google's "this request is not authorized" error tile. A misconfigured build should look unfinished, not broken.

<small>[comps/static_map.go:398](https://github.com/rohanthewiz/grmob/blob/master/comps/static_map.go#L398)</small>

### type StockQuote

```go
type StockQuote struct {
	// Symbol is the drawn ticker symbol ("AAPL"). It is also the quote's
	// identity on the tape: two quotes with the same Symbol are told apart by
	// their order, so keep symbols unique where the tape can be reordered.
	Symbol string

	// Name is spoken before the symbol and never drawn ("Apple"). Symbols are
	// read letter by letter, or worse, as a word ("MSFT", "SNAP"), so a name
	// is what makes the tape listenable. Empty speaks the symbol alone.
	Name string

	// Price is the last traded price.
	Price float64

	// Change is the absolute movement since the previous close, signed:
	// negative is down. The percentage is derived from it (see percentChange)
	// rather than passed alongside, so the two drawn figures cannot disagree.
	Change float64
}
```

StockQuote is one entry on a StockTicker: a symbol, its last price and its movement since the previous close.

<small>[comps/stock_ticker.go:12](https://github.com/rohanthewiz/grmob/blob/master/comps/stock_ticker.go#L12)</small>

### type StockTicker

```go
type StockTicker struct {
	// Quotes are the tape's contents, in order.
	Quotes []StockQuote

	// Start is the index of the quote drawn first; the ones before it follow
	// the last. Out-of-range values wrap, negative ones included, so a caller
	// can step it with a bare counter. See the type comment.
	Start int

	// Glide makes the tape slide continuously instead of stepping: one full
	// pass of the quotes toward the leading edge every Glide milliseconds,
	// seamlessly, with no patches while it moves. Zero (the default) is the
	// stepping tape. A gliding tape cannot be panned, and it stands still
	// under the platform's reduce-motion setting. See the type comment.
	Glide int

	// Format writes the price and the magnitude of the change. Nil writes two
	// decimal places.
	Format func(float64) string

	// HidePercent drops the percentage after the change, for a tape too
	// narrow for it. The spoken sentence drops it too.
	HidePercent bool

	// RedRises draws a rise red and a fall green, the convention in mainland
	// China, Taiwan, Japan and Korea. The glyphs and spoken words are
	// unchanged. The zero value draws rises green.
	RedRises bool

	// OnTap is called with the quote that was tapped — open the symbol's
	// detail screen. Nil leaves the quotes inert, and registers nothing.
	OnTap func(StockQuote)

	// Label names the tape for screen readers. Empty is "Stock prices".
	Label string

	// UpLabel, DownLabel and UnchangedLabel are the spoken directions, for
	// localisation. Empty is "up", "down" and "unchanged". PercentLabel is
	// spoken after the percentage; empty is "percent".
	UpLabel        string
	DownLabel      string
	UnchangedLabel string
	PercentLabel   string

	// Style is applied to the tape's outer node — the scrolling strip, or the
	// clipping box of a gliding tape — after the widget's own props.
	Style []core.StyleProp
}
```

StockTicker is a one-line tape of stock quotes — symbol, price and movement — that pans sideways: the strip along the top of a markets screen, a watchlist header, a portfolio's holdings at a glance.

	comps.StockTicker{Quotes: []comps.StockQuote{
	    {Symbol: "AAPL", Name: "Apple", Price: 189.12, Change: 1.23},
	    {Symbol: "MSFT", Name: "Microsoft", Price: 411.65, Change: -2.10},
	    {Symbol: "TSLA", Name: "Tesla", Price: 242.00},
	}}

	┌ Scroll (Horizontal; RoleList, "Stock prices") ─────────────────────────────┐
	│ ┌ HBox (listitem) ─────────────┐   ┌ HBox (listitem) ──────────────┐       │
	│ │ AAPL  189.12  ▲ 1.23 (0.65%) │   │ MSFT  411.65  ▼ 2.10 (0.51%)  │  ...→ │
	│ └──────────────────────────────┘   └───────────────────────────────┘       │
	└────────────────────────────────────────────────────────────────────────────┘

#### Controlled, no hooks

Prices are the caller's, and so is the motion. The widget holds no state and starts no timer, so it may be rendered conditionally (inside core.If).

#### Stepping the tape, or gliding it

By default the tape pans under the reader's finger, and a caller who wants it to move steps it with Start: the quote drawn first, wrapping round the end. Each quote is keyed by its symbol, so a step never patches one quote's figures into another's slot: it arrives as one move-children patch that rearranges the quotes the host already has (reconcile's "Keyed children move"), so on the web each quote keeps its element, and focus on a quote stays with it across a tick.

	off := core.NewState(ctx, 0)
	hooks.UseIntervalWhile(ctx, !paused.Get(), func() { off.Set(off.Get() + 1) }, 3*time.Second)
	comps.StockTicker{Quotes: qs, Start: off.Get()}

With Glide set the tape is the broadcast kind instead: it slides continuously toward the leading edge, one full pass every Glide milliseconds, driven by the platform's frame clock through core.Glide, so nothing crosses the bridge while it moves. The shape changes with it:

	┌ HBox (Overflow hidden) ──────────────────────────────────────────────────┐
	│ ┌ HBox copy (Glide; RoleList, "Stock prices") ──┐┌ HBox copy (hidden) ─┐ │
	│ │   AAPL 189.12 ▲ 1.23   MSFT 411.65 ▼ 2.10 ... ││   AAPL 189.12 ...   │ │
	│ └───────────────────────────────────────────────┘└─────────────────────┘ │
	└──────────────────────────────────────────────────────────────────────────┘
	                        ◀── both copies slide their own width per pass

Two copies of the quotes, each gliding its own width, so that as the first leaves the second arrives where it began and the restart is invisible (see core.Glide, "Why the distance is the node's own width"). The second copy is hidden from screen readers — the tape is read once — and its quotes still answer OnTap, since they are what the reader sees half of the time. Each copy keeps its natural width (FlexShrink(0)) inside a box that clips, and carries the gap before its first quote as leading padding, so the seam between copies is the same gap as between quotes. A gliding tape cannot be panned, and Start still picks the quote drawn first.

A pass takes the same time however many quotes there are, so a longer tape moves faster; scale Glide with len(Quotes) for a steady speed.

Core had no looping translate when this widget was written, which is why the stepping form came first and is still the default: it works for a reader who has asked the system for less motion (a gliding tape stands still then, showing only what fits), and a caller who steps the tape owns the pause switch that content moving on its own for more than five seconds needs (WCAG 2.2.2, Pause, Stop, Hide). A caller who glides owns that switch too, and Glide zero is the stepping tape, so a paused glide is a tape the reader can pan. Scrolling with core.ScrollIntoView was never a substitute for either: it is one app-wide command, so a ticker issuing it every few seconds would take the command away from the app's own "jump to" links, and would pull the page back to the tape whenever the reader had scrolled it off screen.

#### Direction is never colour alone

Each movement is drawn with a glyph (▲ up, ▼ down) and spoken with a word ("up", "down", "unchanged"); the colour reinforces the glyph and never replaces it. Red-green is the most common colour-vision deficiency, and the pair this widget defaults to is exactly that pair.

Unlike StatTile, which refuses to guess whether up is good, the colours here are on by default: on a price tape the convention is the meaning, and every market uses one. Which one differs, though. Most of the world draws a rise green; mainland China, Taiwan, Japan and Korea draw it red. RedRises swaps the pair, and the zero value is the more common reading.

#### Numbers

Format writes the price and the size of the change; nil writes two decimal places. The sign is the widget's, not Format's: Format is handed the magnitude and the widget adds the glyph, so a currency formatter that puts its own minus in a different place cannot produce "▼ -$2.10". The percentage is always two places, because it is a ratio and not money.

#### Accessibility

Each quote is one stop for a screen reader, read as a sentence: "Apple, AAPL, 189.12, up 1.23, 0.65 percent". Its drawn parts are hidden, so the glyph is never read out as "black up-pointing triangle". The tape itself is a labelled list (Label, "Stock prices" by default). With OnTap set each quote becomes a button instead of a list item, and the tape a labelled group, because a list item and a button are two roles and a node has one.

#### Theme roles read

	Symbol       Typography.Body, bold
	Price        Typography.Body
	Movement     Typography.Caption; Success / Error ink tones, or
	             Colors.TextSecondary when unchanged
	Gaps         Spacing.LG between quotes, Spacing.XS within one

<small>[comps/stock_ticker.go:142](https://github.com/rohanthewiz/grmob/blob/master/comps/stock_ticker.go#L142)</small>

#### func (StockTicker) Render

```go
func (s StockTicker) Render(ctx *core.Context) *core.Node
```

<small>[comps/stock_ticker.go:201](https://github.com/rohanthewiz/grmob/blob/master/comps/stock_ticker.go#L201)</small>

### type Stopwatch

```go
type Stopwatch struct {
	// Since is when the current run started. Read only while Running.
	Since time.Time

	// Elapsed is time banked from earlier runs, and the whole reading while
	// paused. Zero for a stopwatch that has never been paused.
	Elapsed time.Duration

	// Running says whether the current run is counting.
	Running bool

	// Format writes the digits. It receives the elapsed time already
	// truncated to a whole second. Nil uses the phone-timer format: M:SS
	// under an hour, H:MM:SS at or over one.
	Format func(time.Duration) string

	// Size is the digits' font size in px; 0 means 40, as in DigitalClock.
	Size float64

	// Color inks the digits; empty uses the theme's TextPrimary.
	Color string

	// Hidden removes the widget from display and stops its tick.
	Hidden bool

	// AccessibilityLabel overrides the spoken elapsed time.
	AccessibilityLabel string

	// Style is applied last, to the digits.
	Style []core.StyleProp
}
```

Stopwatch draws time elapsed, one tick a second, and can be paused and resumed without losing what it has counted.

	comps.Stopwatch{Since: startedAt.Get(), Elapsed: banked.Get(), Running: running.Get()}

It is Countdown counting the other way, and it is the simpler of the two: there is no deadline, so there is nothing to report and no OnDone.

#### The caller holds the two numbers, and why there are two

A stopwatch that knew only when it started could not be paused: the instant the finger lifts is not recorded anywhere, so on the next render the widget would either keep counting or forget everything. So the state is the pair every stopwatch keeps — the time banked from earlier runs, and the start of the current one — and the reading is their sum:

	Elapsed + (Running ? now − Since : 0)

which makes the four moves assignments the caller can write inline:

	start    Since = time.Now();  Elapsed = 0;                     Running = true
	pause    Elapsed += time.Since(Since);                         Running = false
	resume   Since = time.Now();                                   Running = true
	reset    Elapsed = 0;                                          Running = false

The pair lives with the caller rather than in the widget for the reason SliderRow's draft does: state held here would be state the app cannot save, restore or show anywhere else, and a stopwatch is exactly the thing an app wants to keep running across a screen change.

#### No hundredths

Real stopwatches show hundredths and this one shows seconds, because a core.State change requests a render of the whole tree: a centisecond stopwatch would charge the app a hundred render passes a second to animate two digits. A lap timer that genuinely needs them wants a renderer-side clock, which is what core.Spin is for animation and what no core primitive offers for text.

The reading is rounded \*down\*, the opposite of Countdown's rounding and for the same reason: a stopwatch never claims more elapsed time than has actually passed, so 0:00 covers the first second exactly as a phone's does.

#### Ticking

hooks.UseIntervalWhile again, active while Running and not Hidden. There is no exception for a hidden one, because unlike Countdown it owes nobody a callback — a hidden stopwatch has nothing to do but keep its arithmetic, which is the caller's two fields and needs no ticks at all. It therefore holds a hook and is not conditional-safe; see Countdown.

#### Theme roles read

	Digits   Colors.TextPrimary, unless Color says otherwise

<small>[comps/timers.go:278](https://github.com/rohanthewiz/grmob/blob/master/comps/timers.go#L278)</small>

#### func (Stopwatch) Render

```go
func (s Stopwatch) Render(ctx *core.Context) *core.Node
```

Render arms the tick and draws the digits.

<small>[comps/timers.go:311](https://github.com/rohanthewiz/grmob/blob/master/comps/timers.go#L311)</small>

### type ThreadMessage

```go
type ThreadMessage struct {
	// Key identifies the message for as long as it exists: an ID from the
	// server, not an index. It is the row's identity, and the only thing
	// that tells a host which row the reader was looking at when an older
	// page lands above it.
	Key string

	Text   string
	Sender string
	Mine   bool
	// Time is drawn as given; see MessageBubble.Time.
	Time string
}
```

ThreadMessage is one message in a MessageThread.

<small>[comps/message_thread.go:6](https://github.com/rohanthewiz/grmob/blob/master/comps/message_thread.go#L6)</small>

### type Timer

```go
type Timer struct {
	// Timer is the timer shown.
	Timer timer.Timer

	// OnChange receives the timer that should replace it. Nil reports
	// ConcernTimerInert.
	OnChange func(timer.Timer)

	// Presets are the one-tap lengths. Nil offers 1, 5, 10, 15 and 30 minutes
	// and an hour; an empty, non-nil slice offers none.
	Presets []time.Duration

	// AddTime is what the middle button adds to a timer under way. Zero is one
	// minute; negative leaves the button out.
	AddTime time.Duration

	// DoNotDisturbAccess is the platform's answer about
	// permission.DoNotDisturb; hooks.TimerRinger.DoNotDisturbAccess has it.
	DoNotDisturbAccess permission.Status

	// HideDoNotDisturb leaves the Do Not Disturb section out.
	HideDoNotDisturb bool

	// Size is the digits' font size in px; 0 means 56, as in AlarmRinging.
	Size float64

	// Style is applied to the outer column after its defaults.
	Style []core.StyleProp
}
```

Timer sets, runs and controls one timer, with an option to keep the phone in Do Not Disturb for as long as it runs.

	t := core.NewState(ctx, timer.Timer{ID: "tea", Label: "Tea", Length: 4 * time.Minute})
	ringer := hooks.UseTimer(ctx, t.Get(), hooks.TimerOptions{
	    Haptics: true, Notify: true,
	    OnDone:  func(timer.Timer) { t.Set(t.Get().Reset()) },
	})
	comps.Timer{Timer: t.Get(), OnChange: t.Set, DoNotDisturbAccess: ringer.DoNotDisturbAccess()}

	idle                                  running / paused
	┌───────────────────────────────┐     ┌───────────────────────────────┐
	│              Tea              │     │              Tea              │
	│ [0 hr ▾] [4 min ▾] [0 sec ▾]  │     │             3:42              │
	│ (1 min)(5 min)(10 min) …      │     │ [ Pause ][ +1 min ][ Cancel ] │
	│ [           Start           ] │     │                               │
	│ Do Not Disturb         ( ●─)  │     │ Do Not Disturb         ( ●─)  │
	│ …                             │     │ …                             │
	└───────────────────────────────┘     └───────────────────────────────┘

It is AlarmRow's counterpart for a length instead of a time of day, and it divides the work the same way: package timer is the arithmetic, hooks.UseTimer rings and drives Do Not Disturb, and this widget draws the value and reports the next one. TimerRinging is the panel for when it is up.

#### Every control is one assignment

The caller holds a timer.Timer, and each control calls OnChange with the timer that should replace it: Start's is Timer.Start(now), a preset's is the same timer with another Length. So OnChange is a setter, the app can save what it is given, and a timer started from somewhere else shows here.

#### It holds a hook, so it is not conditional-safe

A running timer has to be redrawn each second, so the widget owns a tick, as Countdown does, and the same rule follows: render it on every pass, in a stable position. The tick runs only while the timer does. Ringing is not this widget's job and does not depend on it being on screen.

#### Do Not Disturb

The section is a DoNotDisturbSettings over the timer's own DoNotDisturb, and its doc covers the contact groups and the access it needs. It stays usable while the timer runs; hooks.UseTimer applies a change at once. It is left out where the platform has no such thing (DoNotDisturbAccess is Unavailable: iOS and browsers), because a switch no one can ever turn on is clutter in a timer. Set HideDoNotDisturb to leave it out everywhere.

#### Accessibility

The digits are one element that says the time in words ("3 minutes 42 seconds remaining"), for the reason Countdown gives, and are not a live region. The three length pickers are named Hours, Minutes and Seconds and sit in a group named "Timer length" that says the whole of it.

#### Theme roles read

	Label      Typography.Subtitle, Colors.TextSecondary
	Digits     Colors.TextPrimary
	Pickers    Components.Input, through core.Select
	Presets    Chip's
	Gaps       Spacing.SM and MD

<small>[comps/timer.go:87](https://github.com/rohanthewiz/grmob/blob/master/comps/timer.go#L87)</small>

#### func (Timer) Render

```go
func (w Timer) Render(ctx *core.Context) *core.Node
```

<small>[comps/timer.go:117](https://github.com/rohanthewiz/grmob/blob/master/comps/timer.go#L117)</small>

### type TimerRinging

```go
type TimerRinging struct {
	// Timer is the one that finished, from TimerRinger.Ringing.
	Timer timer.Timer

	OnStop func()

	// OnRepeat runs the timer again. Nil leaves the button out. The caller
	// answers the ring as well as restarting: ringer.Dismiss, then
	// t.Set(t.Get().Reset().Start(time.Now())).
	OnRepeat func()

	// Style is applied last, to the panel.
	Style []core.StyleProp
}
```

TimerRinging is the panel a timer puts up when it is done.

	ringer := hooks.UseTimer(ctx, t.Get(), opts)
	done, ringing := ringer.Ringing()
	core.If(ringing, comps.TimerRinging{Timer: done, OnStop: ringer.Dismiss})

	          ┌───────────────────────┐
	          │       Time's up       │   display size
	          │      Tea · 4 min      │   label and length
	          │                       │
	          │ [        Stop       ] │   filled
	          │ [       Repeat      ] │   outlined, with OnRepeat
	          └───────────────────────┘

It has no hooks, so unlike Timer it may be rendered conditionally, and is meant to be.

#### Why Stop is the big button

AlarmRinging makes Snooze the easy target because dismissing an alarm by mistake costs the morning. A timer has done its job when it rings, the person is awake, and what they want is quiet.

#### Accessibility

The panel is an alert (core.RoleAlert) named by a sentence, "Time's up, Tea, 4 minutes", so a reader announces it as it appears. The words inside are hidden so they are not read twice.

<small>[comps/timer.go:356](https://github.com/rohanthewiz/grmob/blob/master/comps/timer.go#L356)</small>

#### func (TimerRinging) Render

```go
func (r TimerRinging) Render(ctx *core.Context) *core.Node
```

<small>[comps/timer.go:371](https://github.com/rohanthewiz/grmob/blob/master/comps/timer.go#L371)</small>

### type TypingIndicator

```go
type TypingIndicator struct {
	// Visible shows the indicator and runs its animation. False (the zero
	// value) is Display none with the interval paused. See the type doc for
	// why this is a field and not a core.If.
	Visible bool

	// Who is the person typing ("Ana"). It feeds the default Label and
	// nothing else.
	Who string

	// Label is the spoken name, and the caption's text when Caption is set.
	// Empty gives Who + " is typing", or "Typing" when Who is empty too. Set
	// it to localise, or for a group chat ("Ana and Rui are typing").
	Label string

	// Caption draws Label beside the dots. Off by default, because the dots
	// usually sit where the next bubble will appear and say enough there.
	Caption bool

	// Style is applied to the outer row — the placement, as with
	// MessageBubble — after its defaults.
	Style []core.StyleProp
}
```

TypingIndicator is the three dots a chat draws while the other side is writing: a small theirs-coloured bubble on the leading side, one dot after another darkening in turn, with an optional "Ana is typing" caption.

	comps.TypingIndicator{Visible: anaTyping.Get(), Who: "Ana"}

	┌ Row  justify=start  role=status  label="Ana is typing" ─┐
	│ ┌ Row  Surface + hairline ┐                             │
	│ │   ●   ○   ○             │  Ana is typing   (Caption)  │
	│ └─────────────────────────┘                             │
	└─────────────────────────────────────────────────────────┘
	      ▲ the dark dot moves one place every typingBeat

#### Visible, and why the widget is never left out

A typing indicator is conditional by nature — it is there only while somebody types — and the animation needs two hook slots (the phase and its interval). Those two facts collide: a widget that owns hooks must render on every pass, in the same place, or every hook after it shifts onto a neighbour's slot. So the switch is a field, not a core.If around the widget:

	comps.TypingIndicator{Visible: typing}        // right
	core.If(typing, comps.TypingIndicator{...})   // wrong: a conditional hook

Hidden is Display none — Spinner.Hidden's answer — so the tree keeps its shape both ways and showing the indicator is a style patch, not an inserted subtree. The interval is hooks.UseIntervalWhile keyed on Visible, so a hidden indicator costs one goroutine wake per beat and no render pass; comps.Countdown's ticking is the precedent.

The zero value is hidden. That is the safe way round for a widget whose visible state costs render passes: forgetting the field draws nothing, rather than animating for the life of the screen.

#### How the dots move: opacity

Every dot is the same fill, Colors.TextPrimary, and the phase picks which one is drawn at full strength; the other two rest at typingRestAlpha. Each carries a core.Transition, so a dot eases between the two alphas, and Go sends one patch per beat (two dots change); every frame between the beats is the platform's.

The first build eased between two background colours, because core.Style had no opacity then. That needed a second tone that reads on the bubble in every theme, and finding one took three tries: TextSecondary already carries an alpha byte in DefaultTheme, so dimming it further did nothing; Border is 1.26:1 on the page and vanished; ControlBorderColor() worked. One colour at two alphas asks the theme for nothing but its text colour, which is legible on Surface by definition, so a custom theme cannot break the resting dots. The dark dot states Opacity(1) rather than leaving the field unset, so both states are written the same way and neither depends on what an absent key means to a renderer.

This is not Spinner's old mistake restated. Spinner stepped twelve passes a second to fake a rotation a renderer could do itself, and core.Spin removed it. Here there is no native primitive to hand the loop to (a looping transition is what core.Spin's doc declines to generalise), the rate is two and a half passes a second, and it runs only while somebody is typing.

#### Reduce Motion

Each host drops the Transition on its own side (core.Transition, "Reduced motion") and nothing tells Go, so under the setting the interval still steps the phase and the dots change alpha without the ease. The dots are six points across and the change is one grey to another, so the un-eased form is a quiet blink rather than a flash, seen as one on all three hosts.

#### Accessibility

The whole widget is one RoleStatus stop named by Label — a polite live region, announced when it appears. The dots and the caption are hidden from assistive technology: the dots are decoration, and the caption repeats the name. The phase changes only the dots' opacity, so the name is stable and a beat re-announces nothing. On Android that takes the hiding as well as the name: a fade inside a live region counts as a change of it there, and TalkBack said "Ana is typing" between a reader's every two stops until the renderer stopped reporting changes among contents that are all hidden (N-152). A visible child in here would bring that back. Hidden is display:none and is not announced.

#### Theme roles read

	Bubble        Colors.Surface fill, Colors.BorderColor() hairline — theirs,
	              as MessageBubble draws it, so the dots read as a bubble
	              about to arrive
	Dots          Colors.TextPrimary, at typingRestAlpha except the dark one
	Caption       Typography.Caption, Colors.TextSecondary

<small>[comps/typing_indicator.go:99](https://github.com/rohanthewiz/grmob/blob/master/comps/typing_indicator.go#L99)</small>

#### func (TypingIndicator) Render

```go
func (ti TypingIndicator) Render(ctx *core.Context) *core.Node
```

Render takes two hook slots, unconditionally, and then draws Row(bubble(dot × 3), caption?).

<small>[comps/typing_indicator.go:162](https://github.com/rohanthewiz/grmob/blob/master/comps/typing_indicator.go#L162)</small>

