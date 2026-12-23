# Package core — Device services

```go
import "github.com/rohanthewiz/grmob/core"
```

Audio, the camera and taking a photo, clipboard, the share sheet, haptics, local notifications, Do Not Disturb, compass heading, location, maps, the app lifecycle, and the window's size and fold.

One of 11 topic pages of [package core](core.md), which has the package overview and an index of every topic. This page documents the declarations in `core/audio.go`, `core/camera.go`, `core/barcode.go`, `core/photo.go`, `core/clipboard.go`, `core/share.go`, `core/haptics.go`, `core/notifications.go`, `core/donotdisturb.go`, `core/heading.go`, `core/location.go`, `core/mapview.go`, `core/lifecycle.go`, `core/window.go`.

## Index

- [Constants](#constants) — `BarcodeQuietMs`, `DefaultMapZoom`
- [Variables](#variables) — `ErrNoPhoto`
- [`func AlarmAnswered`](#func-alarmanswered)
- [`func AngleDelta`](#func-angledelta)
- [`func AudioLoad`](#func-audioload)
- [`func AudioPause`](#func-audiopause)
- [`func AudioPlay`](#func-audioplay)
- [`func AudioSeek`](#func-audioseek)
- [`func AudioSetRate`](#func-audiosetrate)
- [`func AudioSkip`](#func-audioskip)
- [`func AudioStop`](#func-audiostop)
- [`func AudioToggle`](#func-audiotoggle)
- [`func CameraView`](#func-cameraview)
- [`func CancelNotification`](#func-cancelnotification)
- [`func Cardinal`](#func-cardinal)
- [`func DistanceMeters`](#func-distancemeters)
- [`func FormatLatLng`](#func-formatlatlng)
- [`func FormatRegion`](#func-formatregion)
- [`func Haptic`](#func-haptic)
- [`func HeadingActive`](#func-headingactive)
- [`func LocationAcquiring`](#func-locationacquiring)
- [`func LocationActive`](#func-locationactive)
- [`func MapView`](#func-mapview)
- [`func Marker`](#func-marker)
- [`func NormalizeDegrees`](#func-normalizedegrees)
- [`func OnAudioStatus`](#func-onaudiostatus)
- [`func OnHeading`](#func-onheading)
- [`func OnLifecycle`](#func-onlifecycle)
- [`func OnLocation`](#func-onlocation)
- [`func OnMapTap`](#func-onmaptap)
- [`func OnMarkerTap`](#func-onmarkertap)
- [`func OnNotificationTap`](#func-onnotificationtap)
- [`func OnRegionChange`](#func-onregionchange)
- [`func OnRingingAlarmTap`](#func-onringingalarmtap)
- [`func OnWindow`](#func-onwindow)
- [`func ParseLatLng`](#func-parselatlng)
- [`func PostNotification`](#func-postnotification)
- [`func ReadClipboard`](#func-readclipboard)
- [`func ReceiveAudioStatus`](#func-receiveaudiostatus)
- [`func ReceiveHeading`](#func-receiveheading)
- [`func ReceiveLifecycle`](#func-receivelifecycle)
- [`func ReceiveLocation`](#func-receivelocation)
- [`func ReceiveWindow`](#func-receivewindow)
- [`func SetDoNotDisturb`](#func-setdonotdisturb)
- [`func Share`](#func-share)
- [`func ShowUserLocation`](#func-showuserlocation)
- [`func StartHeading`](#func-startheading)
- [`func StartLocation`](#func-startlocation)
- [`func StopDoNotDisturb`](#func-stopdonotdisturb)
- [`func StopHeading`](#func-stopheading)
- [`func StopLocation`](#func-stoplocation)
- [`func SweepNotifications`](#func-sweepnotifications)
- [`func TakePhoto`](#func-takephoto)
- [`func WrapLongitude`](#func-wraplongitude)
- [`func WriteClipboard`](#func-writeclipboard)
- [`type AudioOpt`](#type-audioopt)
    - [`func AudioAutoplay`](#func-audioautoplay)
    - [`func AudioStartAt`](#func-audiostartat)
    - [`func AudioWithRate`](#func-audiowithrate)
- [`type AudioState`](#type-audiostate)
- [`type AudioStatus`](#type-audiostatus)
    - [`func CurrentAudioStatus`](#func-currentaudiostatus)
    - [`func (AudioStatus) Loaded`](#func-audiostatus-loaded)
    - [`func (AudioStatus) Progress`](#func-audiostatus-progress)
- [`type AudioTrack`](#type-audiotrack)
- [`type Barcode`](#type-barcode)
- [`type BarcodeFormat`](#type-barcodeformat)
    - [`func BarcodeFormats`](#func-barcodeformats)
- [`type CameraFacing`](#type-camerafacing)
    - [`func CameraFacings`](#func-camerafacings)
- [`type CameraNode`](#type-cameranode)
- [`type CameraProp`](#type-cameraprop)
    - [`func CameraActive`](#func-cameraactive)
    - [`func CameraStyle`](#func-camerastyle)
    - [`func OnBarcode`](#func-onbarcode)
    - [`func OnCapture`](#func-oncapture)
    - [`func OnError`](#func-onerror)
    - [`func SetFacing`](#func-setfacing)
    - [`func WithFlash`](#func-withflash)
    - [`func WithOverlay`](#func-withoverlay)
    - [`func WithStyle`](#func-withstyle)
- [`type CameraRef`](#type-cameraref)
    - [`func UseCameraRef`](#func-usecameraref)
    - [`func (*CameraRef) Apply`](#func-cameraref-apply)
    - [`func (*CameraRef) Capture`](#func-cameraref-capture)
- [`type ColorScheme`](#type-colorscheme)
- [`type DoNotDisturb`](#type-donotdisturb)
    - [`func (DoNotDisturb) Normalize`](#func-donotdisturb-normalize)
    - [`func (DoNotDisturb) WithOthers`](#func-donotdisturb-withothers)
    - [`func (DoNotDisturb) WithPriority`](#func-donotdisturb-withpriority)
- [`type DoNotDisturbAlert`](#type-donotdisturbalert)
    - [`func DoNotDisturbAlerts`](#func-donotdisturbalerts)
- [`type Fold`](#type-fold)
- [`type FoldOrientation`](#type-foldorientation)
- [`type FoldState`](#type-foldstate)
- [`type HapticKind`](#type-haptickind)
    - [`func HapticKinds`](#func-haptickinds)
- [`type Heading`](#type-heading)
    - [`func CurrentHeading`](#func-currentheading)
    - [`func (Heading) Cardinal`](#func-heading-cardinal)
- [`type LifecycleState`](#type-lifecyclestate)
    - [`func CurrentLifecycle`](#func-currentlifecycle)
- [`type LocalNotification`](#type-localnotification)
- [`type Location`](#type-location)
    - [`func CurrentLocation`](#func-currentlocation)
- [`type NotificationAlarm`](#type-notificationalarm)
- [`type Photo`](#type-photo)
    - [`func (Photo) Bytes`](#func-photo-bytes)
    - [`func (Photo) OK`](#func-photo-ok)
- [`type PhotoOptions`](#type-photooptions)
- [`type PhotoStatus`](#type-photostatus)
    - [`func PhotoStatuses`](#func-photostatuses)
- [`type Posture`](#type-posture)
- [`type Region`](#type-region)
    - [`func ParseRegion`](#func-parseregion)
- [`type SafeInsets`](#type-safeinsets)
- [`type SizeClass`](#type-sizeclass)
- [`type Window`](#type-window)
    - [`func CurrentWindow`](#func-currentwindow)
    - [`func (Window) Dark`](#func-window-dark)
    - [`func (Window) HeightClass`](#func-window-heightclass)
    - [`func (Window) Posture`](#func-window-posture)
    - [`func (Window) SeparatingFold`](#func-window-separatingfold)
    - [`func (Window) WidthClass`](#func-window-widthclass)
- [`type WindowRect`](#type-windowrect)

## Constants

BarcodeQuietMs is how long a code must be out of view before the hosts report it again. Restated by each host (they never compile with Go); the census in mobile/verify holds them to this value.

```go
const BarcodeQuietMs = 1000
```

<small>[core/barcode.go:123](https://github.com/rohanthewiz/grmob/blob/master/core/barcode.go#L123)</small>

DefaultMapZoom is the scale a Region with no Zoom is drawn at: a neighbourhood, which is close enough to read street names and wide enough to hold more than one marker.

14 rather than comps.DefaultMapZoom's 15, and the difference is the difference between the two widgets. A static map answers "where is this one place"; a live map is usually showing a set, and one level out is about four times the area.

```go
const DefaultMapZoom = 14.0
```

<small>[core/mapview.go:182](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L182)</small>

## Variables

ErrNoPhoto is Bytes' answer for a Photo that holds no picture: any status but PhotoTaken.

```go
var ErrNoPhoto = errors.New("grmob: no photo was taken")
```

<small>[core/photo.go:204](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L204)</small>

## Functions

### func AlarmAnswered

```go
func AlarmAnswered(id string)
```

AlarmAnswered tells the host that the ring the app took over from the alarm notification id (see OnRingingAlarmTap) has been answered — dismissed, snoozed or timed out on the app's own screen — so the host can undo what it did to show the app for it. On Android that is showing over the lock screen: a full-screen alarm brings the app up without unlocking, and it stays up only until this call, after which the keyguard covers it again rather than leaving the app open to whoever holds the phone. Elsewhere there is nothing to undo and the call does nothing. hooks.UseAlarms calls it; an app driving alarms by hand calls it once per takeover.

	wire: "notification" {command: "answered", id}

<small>[core/notifications.go:312](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L312)</small>

### func AngleDelta

```go
func AngleDelta(a, b float64) float64
```

AngleDelta is the signed shortest turn from a to b, in (-180, 180]: positive clockwise, negative counter-clockwise.

This is the arithmetic that makes a compass behave at the seam. Plain subtraction says the step from 359 degrees to 1 degree is -358, which is wrong by every measure that matters: it is a two-degree nudge, not most of a lap, and code that treats the difference as a magnitude (a change threshold, a smoothing filter, an animation) gets a spurious lurch once per rotation.

<small>[core/heading.go:163](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L163)</small>

### func AudioLoad

```go
func AudioLoad(track AudioTrack, opts ...AudioOpt)
```

AudioLoad replaces whatever is loaded with track and, by default, starts playing it. An empty URL is dropped here rather than sent, since every host would have to reject it separately and none could report that it had (the same rule OpenURL applies).

The status record is updated optimistically — see the package comment — and subscribers are notified before the command leaves, so a screen that re-renders on the notification already sees the new track.

<small>[core/audio.go:180](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L180)</small>

### func AudioPause

```go
func AudioPause()
```

AudioPause pauses the loaded track, keeping its position.

<small>[core/audio.go:219](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L219)</small>

### func AudioPlay

```go
func AudioPlay()
```

AudioPlay resumes the loaded track. After AudioEnded it starts over from the beginning. With nothing loaded it does nothing.

<small>[core/audio.go:211](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L211)</small>

### func AudioSeek

```go
func AudioSeek(seconds float64)
```

AudioSeek moves playback to the given second. The host clamps it to \[0, duration].

<small>[core/audio.go:239](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L239)</small>

### func AudioSetRate

```go
func AudioSetRate(rate float64)
```

AudioSetRate changes the playback speed; 1 is normal, 1.5 is the podcast listener's favorite. Non-positive rates are ignored — 0 would be a pause spelled confusingly, and the hosts reject it anyway.

<small>[core/audio.go:263](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L263)</small>

### func AudioSkip

```go
func AudioSkip(delta float64)
```

AudioSkip moves playback by delta seconds relative to where it actually is — negative to go back. The host does the arithmetic, not core: the position core knows is up to one status tick old, and a "+30s" computed from a stale number lands somewhere subtly wrong.

<small>[core/audio.go:253](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L253)</small>

### func AudioStop

```go
func AudioStop()
```

AudioStop unloads the track and releases the media session: the lock-screen controls disappear and the status returns to idle. Pause is what a user usually wants; Stop is for "sign out", "this content is no longer available", and the like.

<small>[core/audio.go:274](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L274)</small>

### func AudioToggle

```go
func AudioToggle()
```

AudioToggle plays when paused and pauses when playing — the one-button transport control. Anything else (loading, ended, error) is treated as "please play", which is what a user tapping the button means.

<small>[core/audio.go:229](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L229)</small>

### func CameraView

```go
func CameraView(props ...CameraProp) View
```

<small>[core/camera.go:127](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L127)</small>

### func CancelNotification

```go
func CancelNotification(id string)
```

CancelNotification takes down the notification posted under id, whether it is still on screen or already in the notification list. Cancelling one that is not there is harmless on every host.

<small>[core/notifications.go:243](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L243)</small>

### func Cardinal

```go
func Cardinal(deg float64) string
```

Cardinal names any bearing in degrees, normalising it first so a caller can pass an unwrapped or negative angle.

Each of the sixteen sectors is 22.5 degrees wide and \*centred\* on its point, which is the half worth stating: north is 348.75 through 11.25, not 0 through 22.5, so a bearing one degree west of north reads "N" rather than "NNW". The +11.25 before the divide is what shifts the sector boundaries off the points and onto the gaps between them.

<small>[core/heading.go:134](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L134)</small>

### func DistanceMeters

```go
func DistanceMeters(lat1, lng1, lat2, lng2 float64) float64
```

DistanceMeters is the great-circle distance between two coordinates, by the haversine formula.

Haversine rather than the flat approximation (scale the longitude by cos(lat), then Pythagoras) because the flat one is wrong in exactly the case a map application cares about: it degrades with latitude, and it breaks completely across the antimeridian, where two points a kilometre apart are 360 degrees of longitude apart on paper. The notification filter in this file is a consumer — a device crossing 180° must not be told it has travelled 40,000km — and so is any "within n metres of here" an app writes.

Haversine rather than Vincenty, which is the next step up: Vincenty solves on the ellipsoid and is accurate to millimetres, at the cost of an iterative solver that fails to converge for antipodal points. A third of a percent is already well inside a GPS fix.

<small>[core/location.go:544](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L544)</small>

### func FormatLatLng

```go
func FormatLatLng(lat, lng float64) string
```

FormatLatLng writes the wire form of a point, "lat,lng". See FormatRegion.

<small>[core/mapview.go:411](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L411)</small>

### func FormatRegion

```go
func FormatRegion(r Region) string
```

FormatRegion writes the wire form of a region, "lat,lng,zoom".

Nothing in Go sends one today — the hosts are the writers, in Swift, Kotlin and JavaScript — and this exists so that the format has a Go statement for the harnesses to check those three against, and so a Go-side host (a test, an embedder driving the tree directly) has the same spelling available rather than inventing one.

'f' with -1 precision: the shortest form that round-trips, so 38.7223 stays "38.7223" and a whole degree stays "38". Deliberately not 'g', which switches to exponent form for small numbers — "1e-05" is a valid float in Go and is not what a hand-written host parser expects to find in a comma-separated coordinate.

<small>[core/mapview.go:406](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L406)</small>

### func Haptic

```go
func Haptic(kind HapticKind)
```

Haptic asks the host to play one haptic effect.

A kind outside HapticKinds is dropped here rather than sent: every shell would have to ignore it separately, and an older shell receiving a newer kind already ignores it, so the check in Go only catches a typo'd HapticKind("sucess") at the one place that can log nothing useful either way — the call simply does nothing, same as on a device with no motor.

<small>[core/haptics.go:89](https://github.com/rohanthewiz/grmob/blob/master/core/haptics.go#L89)</small>

### func HeadingActive

```go
func HeadingActive() bool
```

HeadingActive reports whether the sensor is running. Mostly useful to tests and to a debug overlay; a screen wants Heading.Active, which travels with the reading it belongs to.

<small>[core/heading.go:265](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L265)</small>

### func LocationAcquiring

```go
func LocationAcquiring()
```

LocationAcquiring is the host saying the sensor has just started — or started again — and has nothing to report yet.

#### The window it exists for

A refused start stays armed on both natives, because the grant usually arrives after the screen that wants it: the tap that asks is on that screen. When it does arrive the host re-arms and the GPS begins working, but the last thing Go was told is still the refusal, and a cold first fix is tens of seconds away. A screen written to the documented shape — \`case !loc.Available: EmptyState{Hint: loc.Error}\` — therefore prints "location permission not granted" for the whole of that window, about a sensor that is running.

The refusal is the host's statement about a run, so only the host can withdraw it, which is why this is an event a host sends rather than something core could infer: nothing in Go knows that a re-arm happened.

#### Why it is not a field on Location

Because the state it produces is one the record could already express and never reached: \*\*Active and not Received\*\* is a sensor that is running and has said nothing, which is exactly "acquiring". What was missing was a way to get BACK to it after a refusal, not a way to describe it. So this resets the report — the coordinates, the accuracy, the altitude, Received, Error — leaving Available true, because a sensor that accepted the start is one that can try and nobody yet knows better.

The reset is what makes a screen that has never heard of this improve without being touched: with Error cleared and Available true, the arm that used to print the refusal no longer matches, and the arm that draws a spinner does.

Ignored when nothing is running. A host reporting a re-arm with no consumer is a host bug, and acting on it would mean a record moving for a sensor nobody asked for.

<small>[core/location.go:380](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L380)</small>

### func LocationActive

```go
func LocationActive() bool
```

LocationActive reports whether the sensor is running. Mostly useful to tests and to a debug overlay; a screen wants Location.Active, which travels with the fix it belongs to.

<small>[core/location.go:270](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L270)</small>

### func MapView

```go
func MapView(region Region, props ...PropsAndChildren) View
```

MapView is a live map: the platform's own map widget, panned and zoomed by the user, with markers as child nodes.

	core.MapView(core.Region{Lat: 38.7223, Lng: -9.1393, Zoom: 14},
	    core.Width("100%"), core.Height("280px"),
	    core.ShowUserLocation(),
	    core.OnMarkerTap(func(id string) { open(id) }),
	    core.Marker("hall", 38.7223, -9.1393, "The hall"),
	    core.Marker("annex", 38.7251, -9.1402, "The annex"),
	)

Each host draws its platform's map:

	iOS       MapKit, which is free and needs no key
	Android   osmdroid over OpenStreetMap tiles — no key, and no dependency on
	          Play Services being present on the device
	Browser   Leaflet over OpenStreetMap tiles, loaded by the host page
	htmlout   a placeholder box, as CameraView is: a static snapshot has no
	          engine to run and no tiles to fetch

#### When to use comps.StaticMap instead

Almost always, if the question is "where is this". A static map is an image and a hand-off to the platform's maps app: no engine, no tile budget, no key, nothing to keep in step, and the directions the user actually wanted come from the app that has their home address in it.

This node is for the cases that need the map to be \*part of\* the screen: a set of markers to compare, a region the user explores, a position they pick by tapping. Those are interactions, and an image cannot have them.

#### Markers are children, not a prop

The same decision core.TextGrid makes about its rows, for the same reason. A marker set sent as one prop means every marker is re-read whenever any of them moves: the reconciler sees one changed value and the host rebuilds the annotation layer, which on every platform is a visible flicker and on two of them loses the selected callout.

As children they are ordinary nodes. The reconciler pairs them by key, emits an update-props patch for the one marker that moved, an add for the one that appeared and a remove for the one that left — and each host's annotation bookkeeping is the patch handling it already has.

Marker keys itself from its id, so a caller writing core.Marker in a loop gets stable identity without having to remember core.Keyed. See Marker.

#### The map is controlled, with the echo guard a drag needs

Region is Go's statement of where the map should be, and it is applied to the host widget \*only when it changes\*. It is not re-asserted on every patch.

That sounds like a detail and it is the whole usability of the node. A map is the one widget whose value the user changes continuously by touching it: if every render re-centred the host map on Go's Region, then an app that does not echo OnRegionChange back into its own state would snap the map back under the user's finger on the next unrelated re-render — and an app that does echo it would fight its own round trip, because the echo arrives a frame late and moves the map again.

So each host remembers the Region it last applied and compares: Go moving the map is an instruction, and Go merely re-rendering is not. It is the same compromise the text fields and the Slider make — the value shown is Go's except where the finger is the authority — and it has to be implemented the same way in all three live hosts, which mobile/verify and wasm/verify check.

An app that wants the map pinned to its own state does nothing special: it echoes OnRegionChange into state, and every Region it renders is one it chose. An app that wants "show me this place, then let the user wander" renders a constant Region, which is applied once.

#### Two memories, and the one thing that cannot be said

Each host keeps the Region \*Go\* last asked for and, separately, where the \*map\* last came to rest. They are the same value until somebody touches the map, and each direction reads the one that answers its own question — Go changing its mind is an instruction; the map already being there is not.

Folding those into one slot is the bug this contract exists to prevent, and it shipped in all three hosts: a pan wrote the user's Region into the slot the apply path reads, so Go's \*unchanged\* Region read as a change and the next patch to reach the map — a pin dropped, a marker moved, any unrelated re-render — snapped the map back. It survived a unit test because a fake map can be panned without firing the event a real one always fires, and it was found by opening a browser.

The consequence a caller can see is this: re-rendering the \*same\* Region is never a re-centre. An app that pans away and then wants the opening view back cannot get it by handing the same numbers over again, because from here that is indistinguishable from the unrelated re-render above. The remedy is the one this node already recommends — echo OnRegionChange into state, so the Region an app renders tracks where the map is and a "back to the start" button is a genuine change. There is deliberately no imperative recentre command; adding one is a host feature in three languages, and the echo costs one line.

#### Tiles are somebody else's bandwidth

Two of the three hosts draw OpenStreetMap tiles from the project's own servers, which have a usage policy: identify your app, do not bulk download, and expect to be blocked if you send a million tile requests a day. An app shipping this to a real user base should point its host at a tile provider it pays for. That decision lives in each host rather than in this node — it is a URL template in osmdroid's configuration and in Leaflet's layer — because it is a deployment fact rather than a property of the view.

<small>[core/mapview.go:114](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L114)</small>

### func Marker

```go
func Marker(id string, lat, lng float64, title string, props ...PropsAndChildren) View
```

Marker is one pin on a MapView: a child node, keyed by its id.

	core.Marker("hall", 38.7223, -9.1393, "The hall")

#### It keys itself

The key is "marker:" + id, written here rather than left to the caller, which is a departure from how every other keyed child in this framework works — core.List's rows are the caller's to key, and forgetting is a documented mistake with a debug-mode concern behind it.

The difference is that a marker already carries its identity. The id is required, it is what OnMarkerTap reports, and there is no sensible second answer to "which marker is this" — so a caller writing core.Keyed around one would be restating the id, and a caller forgetting to would get the failure keys exist to prevent (a marker layer rebuilt on every change) in the one place it is most expensive.

An empty id is allowed and keys nothing, which is the honest answer for the single unnamed marker a "you are here" view draws: there is nothing to tell it apart from, and nothing will ever report a tap on it by name.

#### A marker is data, not a box

It carries no style and draws no element of its own. Every host reads its props and creates a native annotation; the node exists so the reconciler can address it. Both DOM renderers give it a hidden element, because a patch path is positional and a node with no element would put every later patch in the wrong place — the same reason htmlout and the WASM runtime disagree about Fragment (see htmlout's transparentTypes).

Title is the callout the platform shows when a marker is tapped, and may be empty. It is not an accessibility label: a map's annotations are announced by each platform's own map accessibility, which this framework does not reach into.

<small>[core/mapview.go:337](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L337)</small>

### func NormalizeDegrees

```go
func NormalizeDegrees(deg float64) float64
```

NormalizeDegrees folds any angle into \[0, 360). Negative angles and angles past a full turn both come back on the circle, so -90 is 270 and 730 is 10.

math.Mod alone is not enough: it keeps the sign of its first argument, so -90 comes back as -90 rather than 270.

<small>[core/heading.go:144](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L144)</small>

### func OnAudioStatus

```go
func OnAudioStatus(fn func(AudioStatus)) (cancel func())
```

OnAudioStatus subscribes fn to every status change. The returned function cancels the subscription. fn runs on whichever goroutine delivered the change — a host bridge call, or the app's own AudioLoad — and must not block; the usual body is a State write or a RequestRender.

Most screens want hooks.UseAudio instead, which subscribes once per component and re-renders on each change.

<small>[core/audio.go:293](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L293)</small>

### func OnHeading

```go
func OnHeading(fn func(Heading)) (cancel func())
```

OnHeading subscribes fn to heading changes. The returned function cancels the subscription.

Subscribing does not start the sensor: the two are separate on purpose, because a screen that wants to \*display\* a heading and a screen that wants the sensor \*on\* are not always the same screen (a background service, a second view of one reading). hooks.UseHeading does both, which is what most callers want.

fn runs on whichever goroutine delivered the reading — a host bridge call — and must not block; the usual body is a RequestRender.

<small>[core/heading.go:291](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L291)</small>

### func OnLifecycle

```go
func OnLifecycle(fn func(LifecycleState)) (cancel func())
```

OnLifecycle subscribes fn to lifecycle transitions. The returned function cancels the subscription; calling it more than once is harmless.

Like OnAudioStatus and OnHostEvent, the subscription is process-wide — there is one app and one screen, so there is no context tree to scope it to. A component that subscribes during render must guard against subscribing again on the next pass; hooks.UseLifecycle does that.

fn runs on whichever goroutine delivered the event (see the threading note in host\_events.go) and must not block. Writing State and calling RequestRender are fine from there.

<small>[core/lifecycle.go:92](https://github.com/rohanthewiz/grmob/blob/master/core/lifecycle.go#L92)</small>

### func OnLocation

```go
func OnLocation(fn func(Location)) (cancel func())
```

OnLocation subscribes fn to location changes. The returned function cancels the subscription.

Subscribing does not start the sensor, for the reason OnHeading does not: wanting to \*see\* a position and wanting the GPS \*on\* are not always the same screen. hooks.UseLocation does both.

fn runs on whichever goroutine delivered the fix — a host bridge call — and must not block; the usual body is a RequestRender.

<small>[core/location.go:293](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L293)</small>

### func OnMapTap

```go
func OnMapTap(fn func(lat, lng float64)) BehaviorProp
```

OnMapTap reports where the user tapped on the map, in degrees — the prop a "choose a place" screen is built on.

It does not fire for a tap that hit a marker: that is OnMarkerTap's event, and a host that sent both would make every marker tap also drop a pin. Each host suppresses it the way its own map does — an annotation's hit test runs first on all three.

Like OnRegionChange it crosses as text, "lat,lng", and an unparseable payload is dropped rather than delivered as 0,0.

<small>[core/mapview.go:286](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L286)</small>

### func OnMarkerTap

```go
func OnMarkerTap(fn func(id string)) BehaviorProp
```

OnMarkerTap reports the id of the marker the user tapped — the id given to core.Marker, unchanged.

An id rather than the marker's coordinates, because the id is what the app has an index of. Two markers can share a position (a building with two tenants, a rounded coordinate) and no app wants to identify a row by comparing floats.

<small>[core/mapview.go:264](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L264)</small>

### func OnNotificationTap

```go
func OnNotificationTap(fn func(id string)) (cancel func())
```

OnNotificationTap subscribes fn to taps on the app's notifications; fn receives the ID the tapped notification was posted under. The returned function cancels the subscription.

Like OnDeepLink, a typed wrapper over OnHostEvent and nothing more: core keeps no record of taps, because a tap is an instruction ("show me this") rather than a state anyone reads later. fn runs on the goroutine that delivered the host event and must not block. An empty or absent id is dropped — a subscriber cannot route a tap it cannot identify.

<small>[core/notifications.go:262](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L262)</small>

### func OnRegionChange

```go
func OnRegionChange(fn func(Region)) BehaviorProp
```

OnRegionChange reports where the user moved the map to, after they stop moving it.

"After" is the contract and the hosts enforce it, because a pan is a stream: a finger dragging across a map generates a region per frame, and each one that crossed the bridge would be a full Go render pass. Every host therefore throttles — it reports on the gesture's end, and at a bounded rate during a sustained one — which is the same arrangement the sensors have, for the same reason, and is checked in the same places.

The region arrives through the text callback channel as "lat,lng,zoom", which is how Slider's float crosses and why no new bridge channel was added for this node. A payload that does not parse is dropped rather than delivered as zeros: 0,0 is a real place, and an app that centred on it because of a formatting bug in one host would be looking at the Gulf of Guinea with no error anywhere.

<small>[core/mapview.go:241](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L241)</small>

### func OnRingingAlarmTap

```go
func OnRingingAlarmTap(fn func(id string)) (cancel func())
```

OnRingingAlarmTap subscribes fn to the taps OnNotificationTap hears that landed on an alarm (LocalNotification.Alarm) while it was still ringing, with the ID it was posted under. That includes the launch Android makes on its own when an alarm rings on a locked or sleeping device: the full-screen intent opens the app exactly as a tap would, and is reported as one.

It is what lets an app take a ring over — show its own ringing screen, play its own sound — from the system, which keeps ringing until the app cancels the notification (CancelNotification). hooks.UseAlarms does both. The ordinary subscribers hear the same tap; this one exists so that a tap on a stale missed-alarm banner, which is not ringing, does not start a ring.

	wire: "notification_tap" {id, ringing: true}   ringing absent or false
	                                               for every other tap

Only Android reports ringing taps today. iOS's AlarmKit alert is the system's own screen, with its own Stop and Snooze, and tells the app nothing; an iOS banner chimes once and is never ringing when tapped.

<small>[core/notifications.go:290](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L290)</small>

### func OnWindow

```go
func OnWindow(fn func(Window)) (cancel func())
```

OnWindow subscribes fn to window changes. The returned function cancels the subscription; calling it more than once is harmless.

Process-wide like OnLifecycle, and for the same reason: one app, one window. fn runs on whichever goroutine delivered the event and must not block; writing State and calling RequestRender are fine from there.

<small>[core/window.go:420](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L420)</small>

### func ParseLatLng

```go
func ParseLatLng(s string) (lat, lng float64, ok bool)
```

ParseLatLng reads a host's "lat,lng" payload, for OnMapTap. Same contract as ParseRegion: false rather than zeros.

<small>[core/mapview.go:380](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L380)</small>

### func PostNotification

```go
func PostNotification(n LocalNotification)
```

PostNotification asks the host to show n — now, or at n.At — replacing any notification already showing or scheduled under the same ID. Dropped without an ID or without any text; see the file comment for why the ID is required and for permissions.

<small>[core/notifications.go:198](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L198)</small>

### func ReadClipboard

```go
func ReadClipboard(fn func(text string, ok bool))
```

ReadClipboard asks the host for the clipboard's text and calls fn with the answer, exactly once. See the file comment for what ok means.

With no host registered (a headless test, htmlout) fn runs immediately with ("", false) on the caller's goroutine: there is no platform to ask, and a caller waiting on a reply that can never come would be a hang, not a degradation.

fn is registered before the event is sent, because a native host may answer synchronously inside SendSystemEvent's call and the reply must find its callback already waiting.

<small>[core/clipboard.go:97](https://github.com/rohanthewiz/grmob/blob/master/core/clipboard.go#L97)</small>

### func ReceiveAudioStatus

```go
func ReceiveAudioStatus(s AudioStatus)
```

ReceiveAudioStatus is the typed entry point for a host that builds the status in Go (a test, an embedder). The JSON hosts arrive through ReceiveHostEvent("audio\_status", ...) instead, which decodes into this.

Track metadata is not something a host reports — it only ever echoes the URL — so the incoming Track's URL is matched against the loaded track: the same URL keeps the title, artist and artwork the app supplied; a different one (a host playing something the app did not load, which should not happen but must not corrupt the record) keeps only the URL.

<small>[core/audio.go:315](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L315)</small>

### func ReceiveHeading

```go
func ReceiveHeading(h Heading)
```

ReceiveHeading is the typed entry point for a host that builds the reading in Go (a test, an embedder). The JSON hosts arrive through ReceiveHostEvent("heading", ...) instead, which decodes into this.

Bearings are normalised here rather than trusted: a host that reports 360.0 at north, or a negative azimuth (which Android's getOrientation returns for half the circle — it answers in radians over -pi..pi), would otherwise leak an out-of-range angle into every consumer's arithmetic. This is the one place all four hosts funnel through, so it is the one place the invariant "Magnetic is in \[0, 360)" can actually be established.

Active is core's bookkeeping and is overwritten from the reference count, not taken from the caller: a host does not know how many screens asked.

<small>[core/heading.go:317](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L317)</small>

### func ReceiveLifecycle

```go
func ReceiveLifecycle(s LifecycleState)
```

ReceiveLifecycle is the typed entry point for a host that reports in Go (a test, an embedder). The JSON hosts arrive through ReceiveHostEvent("lifecycle", ...), which decodes into this.

A state that is not one of the three is dropped rather than stored: a newer shell reporting a fourth state to an older app must not leave CurrentLifecycle answering something no switch in that app has an arm for. A repeat of the current state is absorbed silently (see the file comment). Subscribers are notified outside the lock, so one may read CurrentLifecycle, subscribe or cancel from inside its handler.

<small>[core/lifecycle.go:115](https://github.com/rohanthewiz/grmob/blob/master/core/lifecycle.go#L115)</small>

### func ReceiveLocation

```go
func ReceiveLocation(l Location)
```

ReceiveLocation is the typed entry point for a host that builds the fix in Go (a test, an embedder). The JSON hosts arrive through ReceiveHostEvent("location", ...), which decodes into this.

Coordinates are normalised here rather than trusted, which is this function's reason for existing beyond plumbing: it is the one place all four hosts funnel through, so it is the only place the invariant can be established. Latitude is clamped to ±90 and longitude wrapped into (-180, 180] — two rules, because they are two different facts about the sphere. A latitude past the pole is not a place; a longitude past the antimeridian is the same meridian spelled the long way round, and clamping it would move the device to the far side of the Pacific.

Active is core's bookkeeping and is overwritten from the reference count rather than taken from the caller: a host does not know how many screens asked.

<small>[core/location.go:322](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L322)</small>

### func ReceiveWindow

```go
func ReceiveWindow(w Window)
```

ReceiveWindow is the typed entry point for a host that reports in Go (a test, an embedder). The JSON hosts arrive through ReceiveHostEvent("window", ...), which decodes into this.

Validation is split by what a bad value would do downstream:

  - A negative, NaN or infinite size drops the whole report. A layout that divides by the width or sizes a pane from it would otherwise produce nonsense, and the previous report is a better guess than garbage.
  - A fold whose state or orientation is not one core knows is dropped on its own and the size kept, the same forward-compatibility stance as ReceiveLifecycle: a newer shell's fifth posture must not reach a switch in an older app that has no arm for it, but the window it measured is still true.

Received is set here, whatever the caller passed, since arriving through this function is what receiving means. A repeat of the current window is absorbed silently. Subscribers are notified outside the lock.

<small>[core/window.go:451](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L451)</small>

### func SetDoNotDisturb

```go
func SetDoNotDisturb(id string, until time.Time, d DoNotDisturb)
```

SetDoNotDisturb makes the phone's Do Not Disturb match d until the given time. With d.On it starts, or updates the session already running under id (a new end time, a changed group); without it, or with an until that is not in the future, it is StopDoNotDisturb(id).

id names whose session it is, so that whoever ends one ends their own. The phone holds one session at a time: starting under a second id replaces the first, and a later stop for the first is ignored. An empty id is dropped, for the reason PostNotification drops one.

Nothing is reported back. Whether it can work is permission.DoNotDisturb's answer, and an app reads that before offering the switch.

<small>[core/donotdisturb.go:191](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L191)</small>

### func Share

```go
func Share(text, url string, done func(ok bool))
```

Share opens the platform's share sheet with text and url, and calls done with whether a sheet was shown: true even if the person then dismisses it, false when none could be (a browser without the Web Share API, no app to take it, no host). A caller with a fallback, such as copying the link, runs it on false.

Either of text and url may be empty, not both: with nothing to share, done runs at once with false and nothing is sent. The two travel separately because the platforms place them separately (the Web Share API's text and url, a link preview above the text on iOS); a host with one slot (Android's EXTRA\_TEXT) joins them with a newline.

done may be nil, for a caller with no fallback. With no host registered (a headless test, htmlout) done runs immediately with false on the caller's goroutine, rather than leaving the caller waiting on a reply that cannot come.

Call it from a tap handler. A browser shows the sheet only during a user gesture, and the natives present it over the screen the person is looking at, so a share from a timer can be refused on the web.

<small>[core/share.go:81](https://github.com/rohanthewiz/grmob/blob/master/core/share.go#L81)</small>

### func ShowUserLocation

```go
func ShowUserLocation() BehaviorProp
```

ShowUserLocation asks the host's map to draw the user's position — the blue dot, with the platform's own styling and its own accuracy halo.

It is the host's location, not core.Location's. Every map SDK has this built in, reads the OS permission itself, and tells Go nothing about where anybody is. A screen that needs the coordinates wants hooks.UseLocation, which is a separate feature that happens to need the same permission — see core.Location's "What this is not".

The dot needs that permission. On a platform where it has not been granted, every one of these hosts draws the map and no dot, with nothing reported: a map is still a map. An app that wants to explain the absence has to check the permission itself, which is what permission.Location is for.

<small>[core/mapview.go:216](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L216)</small>

### func StartHeading

```go
func StartHeading()
```

StartHeading asks the host to begin reporting compass headings, and is balanced by StopHeading — see "Reference counting" in the package comment.

On a browser this is also the permission moment: Safari's DeviceOrientationEvent.requestPermission must be called from inside a user gesture, and the host runtime makes that call here rather than exposing a separate permission API. A start that happens outside a gesture is refused by the browser and comes back as an "available: false" event carrying the reason, which is why Heading.Error exists.

<small>[core/heading.go:217](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L217)</small>

### func StartLocation

```go
func StartLocation()
```

StartLocation asks the host to begin reporting position fixes, and is balanced by StopLocation — the reference counting heading.go describes, and for the same reason twice over: GPS is the most expensive sensor on the device, and two screens that each want the user's position must each be able to let go without blinding the other.

A host that needs an OS permission asks for one here if it has to, and a refusal arrives as an \`available: false\` event with a reason. An app that wants to control when that dialog appears asks first — see the type comment.

<small>[core/location.go:213](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L213)</small>

### func StopDoNotDisturb

```go
func StopDoNotDisturb(id string)
```

StopDoNotDisturb ends the session started under id and puts back what it changed. It does nothing when that session is not the one running — already over, replaced by another id's, or never started — so calling it to be sure is harmless.

<small>[core/donotdisturb.go:214](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L214)</small>

### func StopHeading

```go
func StopHeading()
```

StopHeading releases one Start. The sensor is turned off when the last holder lets go; extra Stops are ignored rather than driving the count negative.

<small>[core/heading.go:239](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L239)</small>

### func StopLocation

```go
func StopLocation()
```

StopLocation releases one Start. The sensor is turned off when the last holder lets go; extra Stops are ignored rather than driving the count negative.

<small>[core/location.go:244](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L244)</small>

### func SweepNotifications

```go
func SweepNotifications(prefix string, fn func(fired []string))
```

SweepNotifications cancels every notification still scheduled under an ID beginning with prefix, and calls fn once with the IDs among the scheduled ones whose time had arrived (see "Sweeping by prefix"). Banners already shown stay. fn may be nil.

An empty prefix is refused (fn runs with no ids and nothing is sent): sweeping everything would take down notifications this caller never posted. With no host registered fn runs at once on the caller's goroutine, as ReadClipboard's does; otherwise on the goroutine that delivers the reply.

<small>[core/notifications.go:377](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L377)</small>

### func TakePhoto

```go
func TakePhoto(opts PhotoOptions, done func(Photo))
```

TakePhoto shows the platform's camera and calls done once with the result: PhotoTaken with the picture, or the reason there is none. See the file comment for each host's camera and for where the picture is kept.

done may be nil only by mistake (a picture nobody hears about is a camera shown for nothing), so a nil done sends nothing.

With no host registered (a headless test, htmlout) done runs immediately with PhotoUnavailable on the caller's goroutine, as ReadClipboard answers a headless read.

Call it from a tap handler. A browser opens its file chooser only during a user gesture, and the natives present the camera over the screen the person is looking at.

The camera permission is asked for as part of the call where the platform needs it (iOS always; Android when the app declares CAMERA in its manifest, which grmob's shell does), so an app does not have to run permission.Request first; one that wants to explain before the system prompt does so, and permission.Check tells it whether the prompt is still to come.

<small>[core/photo.go:270](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L270)</small>

### func WrapLongitude

```go
func WrapLongitude(lng float64) float64
```

WrapLongitude folds a longitude into (-180, 180] by going round rather than by stopping at the edge: 190° east is 170° west, the same meridian, and a clamp would move the point to the antimeridian instead.

Exported because every consumer of a coordinate needs it and getting it wrong is silent — a map centred 20 degrees from where it was asked to be still looks like a map. comps.StaticMap does the same arithmetic for the same reason.

math.Mod keeps the sign of its first argument, so a negative input stays west, and the two adjustments are what carry a value past ±180 round to the other side.

<small>[core/location.go:508](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L508)</small>

### func WriteClipboard

```go
func WriteClipboard(text string)
```

WriteClipboard puts text on the system clipboard. Fire-and-forget, like OpenURL: callable from any goroutine, silent when no host is registered.

An empty string is sent rather than dropped (unlike OpenURL's empty url): clearing the clipboard — after copying a one-time code, say — is a legitimate thing to ask for.

<small>[core/clipboard.go:79](https://github.com/rohanthewiz/grmob/blob/master/core/clipboard.go#L79)</small>

## Types

### type AudioOpt

```go
type AudioOpt interface {
	Apply(*audioLoadConfig)
}
```

AudioOpt configures AudioLoad.

<small>[core/audio.go:130](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L130)</small>

#### func AudioAutoplay

```go
func AudioAutoplay(on bool) AudioOpt
```

AudioAutoplay controls whether AudioLoad starts playing as soon as the host can. The default is true: a tap on "play" that only buffered would need a second tap, and the browser only allows autoplay from inside a user gesture anyway — which a tap handler is.

<small>[core/audio.go:148](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L148)</small>

#### func AudioStartAt

```go
func AudioStartAt(seconds float64) AudioOpt
```

AudioStartAt begins playback at the given second instead of at 0 — the "resume where you left off" option. The host clamps it to the track.

<small>[core/audio.go:154](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L154)</small>

#### func AudioWithRate

```go
func AudioWithRate(rate float64) AudioOpt
```

AudioWithRate sets the initial playback speed; 1 is normal. Non-positive values are ignored.

<small>[core/audio.go:164](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L164)</small>

### type AudioState

```go
type AudioState string
```

AudioState is the player's phase, as the host last reported it (or as core set optimistically; see the package comment).

<small>[core/audio.go:55](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L55)</small>

```go
const (
	AudioIdle    AudioState = "idle"    // nothing loaded
	AudioLoading AudioState = "loading" // buffering, or waiting for the host to answer a Load
	AudioPlaying AudioState = "playing"
	AudioPaused  AudioState = "paused"
	AudioEnded   AudioState = "ended" // played to the end; Play or Seek starts it again
	AudioError   AudioState = "error" // see AudioStatus.Error
)
```

### type AudioStatus

```go
type AudioStatus struct {
	Track    AudioTrack
	State    AudioState
	Position float64
	Duration float64
	Rate     float64
	Error    string // set when State is AudioError
}
```

AudioStatus is everything the app can know about playback. Position and Duration are seconds; Duration is 0 until the host has learned it (a streamed file reports it once the headers arrive). Rate is the playback speed, 1 being normal.

<small>[core/audio.go:82](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L82)</small>

#### func CurrentAudioStatus

```go
func CurrentAudioStatus() AudioStatus
```

CurrentAudioStatus returns the last known status. Safe from any goroutine.

<small>[core/audio.go:280](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L280)</small>

#### func (AudioStatus) Loaded

```go
func (s AudioStatus) Loaded() bool
```

Loaded reports whether a track is loaded, in any state but idle.

<small>[core/audio.go:92](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L92)</small>

#### func (AudioStatus) Progress

```go
func (s AudioStatus) Progress() float64
```

Progress is Position as a fraction of Duration, 0 while Duration is unknown — what a seek slider wants.

<small>[core/audio.go:96](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L96)</small>

### type AudioTrack

```go
type AudioTrack struct {
	URL        string
	Title      string
	Artist     string // the speaker, the band, the podcast host
	Album      string // the series, the show
	ArtworkURL string
}
```

AudioTrack names what to play and how the platform should describe it on the lock screen. Only URL is required; the rest is metadata the media session shows (and, on a phone, is the difference between a notification reading "Unknown" and one reading the sermon's title).

<small>[core/audio.go:70](https://github.com/rohanthewiz/grmob/blob/master/core/audio.go#L70)</small>

### type Barcode

```go
type Barcode struct {
	// Format is the symbology the host read it as.
	Format BarcodeFormat
	// Text is the code's content as text: a URL, a product number, a
	// pairing link. A code whose bytes are not text (rare: a binary QR) is
	// reported with whatever text the platform's detector made of it.
	Text string
}
```

Barcode is one code a CameraView found.

<small>[core/barcode.go:126](https://github.com/rohanthewiz/grmob/blob/master/core/barcode.go#L126)</small>

### type BarcodeFormat

```go
type BarcodeFormat string
```

BarcodeFormat names a barcode symbology.

<small>[core/barcode.go:75](https://github.com/rohanthewiz/grmob/blob/master/core/barcode.go#L75)</small>

```go
const (
	// BarcodeQR is a QR code: the square, two-dimensional code a link or a
	// pairing token travels in.
	BarcodeQR BarcodeFormat = "qr"
	// BarcodeAztec is the two-dimensional code on boarding passes and
	// transit tickets.
	BarcodeAztec BarcodeFormat = "aztec"
	// BarcodeDataMatrix is the small square code on parts and packaging.
	BarcodeDataMatrix BarcodeFormat = "datamatrix"
	// BarcodePDF417 is the stacked code on driving licences and shipping
	// labels.
	BarcodePDF417 BarcodeFormat = "pdf417"
	// BarcodeEAN13 is the retail product code outside North America (and
	// UPC-A with a leading zero, which some hosts report it as).
	BarcodeEAN13 BarcodeFormat = "ean13"
	// BarcodeEAN8 is EAN-13's short form, for small packages.
	BarcodeEAN8 BarcodeFormat = "ean8"
	// BarcodeUPCA is the North American retail product code.
	BarcodeUPCA BarcodeFormat = "upca"
	// BarcodeUPCE is UPC-A's compressed form.
	BarcodeUPCE BarcodeFormat = "upce"
	// BarcodeCode128 is the dense alphanumeric code on shipping labels.
	BarcodeCode128 BarcodeFormat = "code128"
	// BarcodeCode39 is the older alphanumeric code on badges and parts.
	BarcodeCode39 BarcodeFormat = "code39"
	// BarcodeCode93 is Code 39's denser successor.
	BarcodeCode93 BarcodeFormat = "code93"
	// BarcodeITF is Interleaved 2 of 5, numeric, on cartons.
	BarcodeITF BarcodeFormat = "itf"
	// BarcodeCodabar is the numeric code on library books and blood bags.
	BarcodeCodabar BarcodeFormat = "codabar"
)
```

#### func BarcodeFormats

```go
func BarcodeFormats() []BarcodeFormat
```

BarcodeFormats lists every BarcodeFormat, for OnBarcode's "all" and for the census that holds each host to the vocabulary (mobile/verify, wasm/verify).

<small>[core/barcode.go:112](https://github.com/rohanthewiz/grmob/blob/master/core/barcode.go#L112)</small>

### type CameraFacing

```go
type CameraFacing string
```

CameraFacing names which camera to start with.

<small>[core/photo.go:143](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L143)</small>

```go
const (
	// CameraRear is the camera on the back, facing away from the person:
	// the default, and the one a document, a parcel or a view wants.
	CameraRear CameraFacing = "rear"
	// CameraFront is the selfie camera, facing the person holding the phone.
	CameraFront CameraFacing = "front"
)
```

#### func CameraFacings

```go
func CameraFacings() []CameraFacing
```

CameraFacings lists every CameraFacing.

<small>[core/photo.go:154](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L154)</small>

### type CameraNode

```go
type CameraNode struct {
	// OnCapture runs with Photo.Src after every successful Capture through
	// this view's ref, in addition to that Capture's own callback. It is the
	// older shape of the capture event, kept for callers that wired it; a new
	// caller reads the Photo that Capture hands it.
	OnCapture func(string)
	// OnError reports why the preview cannot run; see CameraView.
	OnError func(string)
	// Active opens the camera when true (the default) and releases it when
	// false.
	Active bool
	// Flash fires the flash for a Capture, on a camera that has one. The
	// browser has no flash control and ignores it.
	Flash bool
	// Facing is the camera the preview starts with. Changing it switches
	// cameras live.
	Facing CameraFacing
	// Overlay is drawn over the preview, from its top-leading corner.
	Overlay View
	// Style is layered over the theme's Components.Camera base.
	Style Style
	// Ref names the view for Capture. A view with no ref is a preview that
	// can never be shot, which is a legitimate thing to show (a mirror).
	Ref *CameraRef
	// OnBarcode, when set, makes the view a scanner; see barcode.go.
	OnBarcode func(Barcode)
	// BarcodeFormats are the formats OnBarcode wants; empty means all.
	BarcodeFormats []BarcodeFormat
}
```

CameraNode is CameraView's configuration as its props build it.

<small>[core/camera.go:97](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L97)</small>

### type CameraProp

```go
type CameraProp interface {
	Apply(*CameraNode)
}
```

CameraView is a live viewfinder: the camera's preview drawn in the layout like any other box, with an overlay over it, and a picture taken from Go when the app says so.

	cam := core.UseCameraRef(ctx)

	core.CameraView(cam,
	    core.CameraStyle(core.Width("100%"), core.Height("360px")),
	    core.WithOverlay(scanFrame),           // drawn over the preview
	    core.OnError(func(reason string) { cameraProblem.Set(reason) }),
	)
	core.Button("Shoot", func() {
	    cam.Capture(1600, func(p core.Photo) {
	        if p.OK() { shot.Set(p) }
	    })
	})

Each host draws its platform's camera:

	Android  CameraX: a PreviewView with Preview and ImageCapture use cases,
	         bound to the Activity's lifecycle (GrMobCameraView.kt)
	iOS      AVCaptureSession with a preview layer and an AVCapturePhotoOutput
	         (GrMobCameraView.swift)
	Browser  getUserMedia into a <video>, a picture drawn from a frame onto a
	         canvas (the camera section of grmob-runtime.js)
	htmlout  a placeholder box: a static document has no camera to run

#### When to use TakePhoto instead

Almost always, if the app wants one picture. TakePhoto (photo.go) hands the screen to the platform's own camera, which already has focus, zoom, HDR, the shutter sound and a review step, and it costs the app nothing. This node is for the screens where the preview has to be \*part of\* the app: a frame to line a document up in, a guide over a face, a code scanner's window, a shutter that is the app's own button.

#### Taking the picture: a ref, and the photo channel

A picture is an imperative act on one particular view, so it is named the way core.Focus names its node: by a ref from a hook, handed to the view as one of its props. Capture then travels the same channel TakePhoto does — the "photo" system event, answered by the "photo" host event and decoded by the same code into the same Photo — with one extra key, "camera", naming the view. A host that meets that key takes the picture from the live preview registered under that id instead of opening its camera screen:

	cam.Capture ──SendSystemEvent("photo", {id, camera: "cam-3", maxSize})──▶ host
	           ◀──ReceiveHostEvent("photo", {id, status, src, …})─────────── host

Reusing the channel is the point: there is one result type, one decoder, one set of statuses and one census holding the hosts to them. The ref's id is assigned once per hook slot, so it survives every re-render, and each host keeps a table of the previews on screen by that id.

A capture for a ref whose view is not on screen — not rendered yet, or rendered with CameraActive(false) — answers PhotoUnavailable or PhotoFailed at once rather than waiting for a preview that may never come. A capture in the same handler that first shows the view is that case: the view does not exist until the pass after the handler.

#### Permission and errors

The view asks for the camera permission itself when it first appears, where the platform needs it asked (every platform, for a live preview), so a screen showing a viewfinder does not have to run permission.Request first. What goes wrong is reported through OnError with one of:

	"denied"       the person or a policy refused the camera
	"unavailable"  no camera (the iOS Simulator), or one another app holds
	"unsupported"  the preview runs, but this host cannot scan codes for
	               OnBarcode (a browser without BarcodeDetector)
	anything else  the platform's own message, for a log

The view stays on screen as its themed box (black in every bundled theme) whatever the reason, so the layout holds and the overlay can explain.

#### Lifetime

The camera is opened when the view appears with CameraActive(true) (the default) and released when it leaves the tree or turns inactive. Keeping a screen's viewfinder inactive while a sheet covers it is what saves the battery and turns the camera-in-use indicator off; the natives also release it while the app is in the background, as their lifecycles require.

<small>[core/camera.go:92](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L92)</small>

#### func CameraActive

```go
func CameraActive(active bool) CameraProp
```

CameraActive opens (true, the default) or releases (false) the camera without taking the view out of the layout.

<small>[core/camera.go:300](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L300)</small>

#### func CameraStyle

```go
func CameraStyle(props ...StyleProp) CameraProp
```

CameraStyle applies ordinary style props (core.Width, core.Height, core.BorderRadius, …) to the viewfinder, the way every other node takes them.

<small>[core/camera.go:340](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L340)</small>

#### func OnBarcode

```go
func OnBarcode(fn func(Barcode), formats ...BarcodeFormat) CameraProp
```

OnBarcode makes the viewfinder a scanner: fn runs with each code the host finds in the preview, in the formats named (all of BarcodeFormats when none are). See the top of barcode.go for when a code is reported, and why the detection runs on the host.

fn runs on the event path like any other handler, so it may Set state; the pass that follows renders the result.

<small>[core/barcode.go:142](https://github.com/rohanthewiz/grmob/blob/master/core/barcode.go#L142)</small>

#### func OnCapture

```go
func OnCapture(fn func(string)) CameraProp
```

OnCapture runs with the Src of every successful Capture through this view's ref. See CameraNode.OnCapture.

<small>[core/camera.go:316](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L316)</small>

#### func OnError

```go
func OnError(fn func(string)) CameraProp
```

OnError reports why the preview cannot run: "denied", "unavailable", or a platform message. See CameraView.

<small>[core/camera.go:308](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L308)</small>

#### func SetFacing

```go
func SetFacing(facing CameraFacing) CameraProp
```

SetFacing chooses the camera; changing it on a later render switches the live preview. "front" and "rear" (CameraFront, CameraRear) as untyped strings still compile, which is what callers of the older string signature wrote.

<small>[core/camera.go:292](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L292)</small>

#### func WithFlash

```go
func WithFlash(enabled bool) CameraProp
```

WithFlash fires the flash for each Capture (natives only).

<small>[core/camera.go:282](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L282)</small>

#### func WithOverlay

```go
func WithOverlay(view View) CameraProp
```

WithOverlay draws view over the preview, from its top-leading corner. Give it Width/Height 100% to lay it out against the whole viewfinder.

<small>[core/camera.go:324](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L324)</small>

#### func WithStyle

```go
func WithStyle(style Style) CameraProp
```

WithStyle layers a whole Style over the viewfinder's themed base.

<small>[core/camera.go:331](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L331)</small>

### type CameraRef

```go
type CameraRef struct {
	// contains filtered or unexported fields
}
```

CameraRef names one CameraView so Capture can take its picture. Get one from UseCameraRef and pass it to CameraView as a prop.

<small>[core/camera.go:203](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L203)</small>

#### func UseCameraRef

```go
func UseCameraRef(ctx *Context) *CameraRef
```

UseCameraRef returns a CameraRef that is stable for the lifetime of this hook slot, for the reason UseFocusRef's is: a ref built inline would be a new identity every pass, and the view and the button would name different cameras.

<small>[core/camera.go:225](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L225)</small>

#### func (*CameraRef) Apply

```go
func (r *CameraRef) Apply(c *CameraNode)
```

Apply makes a ref a CameraProp: core.CameraView(cam, …).

<small>[core/camera.go:240](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L240)</small>

#### func (*CameraRef) Capture

```go
func (r *CameraRef) Capture(maxSize int, done func(Photo))
```

Capture takes a picture from this ref's live preview and calls done once with it, exactly as TakePhoto's done is called (see photo.go for the statuses, where the file is kept and what Src is). maxSize caps the longer edge as PhotoOptions.MaxSize does; 0 keeps the camera's full size.

done may be nil when the view's OnCapture is all the caller wants. A nil ref answers PhotoUnavailable.

Call it while the view is on screen and active; see "Taking the picture" on CameraView for what happens otherwise.

<small>[core/camera.go:252](https://github.com/rohanthewiz/grmob/blob/master/core/camera.go#L252)</small>

### type ColorScheme

```go
type ColorScheme string
```

ColorScheme is the system's light or dark mode: what the user chose for the device, as the platform currently reports it.

It is a fact for the app to act on, not a description of what is on screen. The native shells draw their surface and system bars from the Go tree rather than from this (N-085): the window behind a root that states no Background is the light page core.DefaultTheme describes, and the status bar's style follows the colour under it — the innermost painted SafeArea, else the root's Background, else that page. The platform's own controls follow the same colour where the tree leaves them uncoloured — a TabView's strip, a menu's surface, text with no TextColor — light over a light one and dark over a dark one, on both natives (N-086). So an app that ignores the scheme renders as it states on a dark phone, and one that follows it paints its root (or its comps.Screen) in the dark palette's Background and gets light bar icons with it. iOS reads this value from the window scene for that reason: the window itself carries the shell's override. The web's surface is the host page's CSS.

#### Why the record carries it

Following the system's dark mode needs two things: the host saying which mode is on, and the app picking a palette for it. The second is the app's (core.DarkTheme is one it can pick), so what the framework owes is the first, and the window record is where a host already reports a fact about its window whenever the platform says it changed. On Android a dark-mode switch is a configuration change that recreates the Activity and re-reports the window; on iOS it is a trait of the window's scene; in a browser it is a media query. Riding the record means one payload, one dedupe and hooks.UseWindow, rather than a second event and a second subscription API for one string.

	app ◀──"window" {…, scheme: "dark"}── host
	w := hooks.UseWindow(ctx)
	if w.Dark() { ctx = ctx.WithTheme(myDark) }

The empty value means no host has said: a headless run, a shell older than the field. Treat it as light, which is what DefaultTheme and the shells' own surface assume.

<small>[core/window.go:232](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L232)</small>

```go
const (
	ColorSchemeLight ColorScheme = "light"
	ColorSchemeDark  ColorScheme = "dark"
)
```

### type DoNotDisturb

```go
type DoNotDisturb struct {
	// On is whether Do Not Disturb is wanted. The two groups are kept while it
	// is off, so switching it off and on again does not forget them.
	On bool

	// Priority is the answer for starred contacts and priority conversations.
	Priority DoNotDisturbAlert

	// Others is the answer for everybody else.
	Others DoNotDisturbAlert
}
```

DoNotDisturb is a Do Not Disturb setting: whether it is wanted, and what each contact group does while it is on. The zero value is off, and silent for both groups once turned on.

It is a comparable value with no behaviour of its own, so an app can keep it in a State, save it with the rest of its settings, and hand it to comps.DoNotDisturbSettings to edit.

<small>[core/donotdisturb.go:115](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L115)</small>

#### func (DoNotDisturb) Normalize

```go
func (d DoNotDisturb) Normalize() DoNotDisturb
```

Normalize returns d with both groups spelled out and the combination the platform cannot express resolved: an unset or unknown alert becomes Silent, and Others vibrating makes Priority vibrate too (see "Priority is never the quieter group").

<small>[core/donotdisturb.go:131](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L131)</small>

#### func (DoNotDisturb) WithOthers

```go
func (d DoNotDisturb) WithOthers(a DoNotDisturbAlert) DoNotDisturb
```

WithOthers returns d with the Others group set to a. Vibrating for Others makes Priority vibrate as well.

<small>[core/donotdisturb.go:157](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L157)</small>

#### func (DoNotDisturb) WithPriority

```go
func (d DoNotDisturb) WithPriority(a DoNotDisturbAlert) DoNotDisturb
```

WithPriority returns d with the Priority group set to a. Silencing Priority silences Others as well, since Others may not be the louder group.

<small>[core/donotdisturb.go:145](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L145)</small>

### type DoNotDisturbAlert

```go
type DoNotDisturbAlert string
```

DoNotDisturbAlert is what a call or message does while Do Not Disturb is on.

<small>[core/donotdisturb.go:91](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L91)</small>

```go
const (
	// DoNotDisturbSilent makes no sound and no vibration. The zero value of
	// the type means the same thing; see DoNotDisturb.Normalize.
	DoNotDisturbSilent DoNotDisturbAlert = "silent"

	// DoNotDisturbVibrate vibrates without a sound.
	DoNotDisturbVibrate DoNotDisturbAlert = "vibrate"
)
```

#### func DoNotDisturbAlerts

```go
func DoNotDisturbAlerts() []DoNotDisturbAlert
```

DoNotDisturbAlerts lists every alert, in declaration order. For pickers, and for the shell coverage test in mobile/verify.

<small>[core/donotdisturb.go:104](https://github.com/rohanthewiz/grmob/blob/master/core/donotdisturb.go#L104)</small>

### type Fold

```go
type Fold struct {
	State       FoldState
	Orientation FoldOrientation

	// Separating reports whether the platform thinks content should not
	// straddle the fold: always for a half-opened hinge, and for a flat
	// one only when it is a physical seam between two screens. A flat
	// Galaxy Fold's inner display is one continuous panel, so its fold is
	// not separating and a layout may run straight across it.
	Separating bool

	// Occluding reports whether the fold hides pixels — a seam between two
	// panels with real width, like the Surface Duo's. Nothing should be
	// drawn in Bounds when it is true. A folding OLED panel hides nothing and
	// reports a zero-width Bounds on the fold line.
	Occluding bool

	// Bounds is the fold's rectangle in window coordinates. For a
	// non-occluding hinge one dimension is zero: it is a line, and the value
	// that matters is where it sits (X for a vertical hinge, Y for a
	// horizontal one).
	Bounds WindowRect
}
```

Fold is one hinge or seam crossing the window.

<small>[core/window.go:240](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L240)</small>

### type FoldOrientation

```go
type FoldOrientation string
```

FoldOrientation is the direction the hinge \*line\* runs across the window. A vertical hinge splits the window into left and right; a horizontal one into top and bottom.

<small>[core/window.go:111](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L111)</small>

```go
const (
	FoldVertical   FoldOrientation = "vertical"
	FoldHorizontal FoldOrientation = "horizontal"
)
```

### type FoldState

```go
type FoldState string
```

FoldState is how far the hinge is bent.

<small>[core/window.go:96](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L96)</small>

```go
const (
	// FoldFlat is fully open — 180°. A hinge that is flat can still separate
	// content (a dual-screen device's seam), which is why Separating is its
	// own field.
	FoldFlat FoldState = "flat"
	// FoldHalfOpened is bent partway, somewhere around a right angle: the
	// device is standing on its own or being held like a book.
	FoldHalfOpened FoldState = "half_opened"
)
```

### type HapticKind

```go
type HapticKind string
```

HapticKind names one haptic effect. See the table above for what each one maps to on every host.

<small>[core/haptics.go:52](https://github.com/rohanthewiz/grmob/blob/master/core/haptics.go#L52)</small>

```go
const (
	HapticSelection HapticKind = "selection"
	HapticLight     HapticKind = "light"
	HapticMedium    HapticKind = "medium"
	HapticHeavy     HapticKind = "heavy"
	HapticSuccess   HapticKind = "success"
	HapticWarning   HapticKind = "warning"
	HapticError     HapticKind = "error"
)
```

#### func HapticKinds

```go
func HapticKinds() []HapticKind
```

HapticKinds lists every kind, in the order the table above documents them.

It exists for the shell coverage test in mobile/verify rather than for apps: iterating core's own list is what makes adding an eighth kind fail that test until all three shells spell it, instead of the new kind silently doing nothing on whichever shell was forgotten.

<small>[core/haptics.go:75](https://github.com/rohanthewiz/grmob/blob/master/core/haptics.go#L75)</small>

### type Heading

```go
type Heading struct {
	// Magnetic is the bearing relative to magnetic north, in [0, 360).
	Magnetic float64

	// True is the bearing relative to *geographic* north, in [0, 360). The two
	// differ by the local magnetic declination, which is a fraction of a degree
	// in some places and more than 15 degrees in others, so a map application
	// wants this one and a "which way am I facing" readout does not care.
	//
	// It requires the host to know where it is: iOS reports trueHeading only
	// with location authorization, and neither Android's rotation vector nor
	// the browser's orientation events carry it at all. HasTrue says whether
	// the number is real; True is 0 when it is not, and 0 is also a perfectly
	// good northward bearing, which is why the bool exists rather than a
	// sentinel.
	True    float64
	HasTrue bool

	// Accuracy is the reading's error margin in degrees, or -1 when the host
	// does not say. Android reports a bucketed sensor accuracy, iOS a
	// headingAccuracy in degrees, and the browser nothing at all; a large value
	// is the cue to show the platform's figure-eight calibration prompt.
	Accuracy float64

	// Available reports whether this device can produce headings. False before
	// the first event and false forever on a desktop browser; see Received.
	Available bool

	// Received is true once any heading event has arrived, which is what
	// separates "this device has no compass" from "the first reading has not
	// landed yet". A spinner is right for the second and wrong for the first.
	Received bool

	// Active is true while the sensor is running — that is, while the
	// reference count is above zero. It is core's own bookkeeping rather than
	// the host's word, so it flips on the Start call rather than a round trip
	// later.
	Active bool

	// Error is the host's message when it could not start the sensor: a
	// browser motion permission refused, a magnetometer that failed to open.
	// Set alongside Available: false.
	Error string
}
```

Heading is one compass reading. Degrees increase clockwise, so 0 is north, 90 is east, 180 south, 270 west — the convention all three platform APIs and every paper compass share.

<small>[core/heading.go:66](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L66)</small>

#### func CurrentHeading

```go
func CurrentHeading() Heading
```

CurrentHeading returns the last reading, exactly as it arrived — the notification filter described on headingNotifyEpsilon does not apply here. Safe from any goroutine.

<small>[core/heading.go:274](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L274)</small>

#### func (Heading) Cardinal

```go
func (h Heading) Cardinal() string
```

Cardinal returns the 16-point compass abbreviation for the magnetic bearing — "N", "NNE", "NE", ... — which is what a compact readout shows beside (or instead of) the number.

Sixteen points rather than eight or thirty-two: eight is coarse enough that a bearing can sit 22 degrees from the label naming it, and thirty-two needs four-letter names ("NbE") that no reader outside sailing recognises.

<small>[core/heading.go:118](https://github.com/rohanthewiz/grmob/blob/master/core/heading.go#L118)</small>

### type LifecycleState

```go
type LifecycleState string
```

LifecycleState is where the app sits in the platform's foreground / background lifecycle. See the package comment above for the three values.

<small>[core/lifecycle.go:53](https://github.com/rohanthewiz/grmob/blob/master/core/lifecycle.go#L53)</small>

```go
const (
	LifecycleActive     LifecycleState = "active"
	LifecycleInactive   LifecycleState = "inactive"
	LifecycleBackground LifecycleState = "background"
)
```

#### func CurrentLifecycle

```go
func CurrentLifecycle() LifecycleState
```

CurrentLifecycle reports the last state the host announced; active until it has announced anything.

<small>[core/lifecycle.go:75](https://github.com/rohanthewiz/grmob/blob/master/core/lifecycle.go#L75)</small>

### type LocalNotification

```go
type LocalNotification struct {
	// ID identifies the notification for replacement, cancellation and taps.
	// Posting a second notification with the same ID replaces the first,
	// scheduled or shown.
	ID    string
	Title string
	Body  string

	// At schedules the notification for a moment instead of posting it now.
	// The zero value, or any time not after the moment of posting, posts
	// immediately. See "Scheduled notifications" above for what each host
	// promises.
	At time.Time

	// Alarm, when set, presents the notification as a ringing alarm where
	// the app opted in and the user allowed it, and as a banner everywhere
	// else. See "Alarms" above.
	Alarm *NotificationAlarm
}
```

LocalNotification is one banner to post. ID is required; Title and Body may each be empty but not both.

<small>[core/notifications.go:142](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L142)</small>

### type Location

```go
type Location struct {
	// Lat and Lng are degrees, WGS-84 — the datum every platform API and every
	// tile provider here uses, so no conversion happens anywhere in this
	// framework.
	Lat, Lng float64

	// Accuracy is the horizontal radius of the fix in metres: the device
	// believes it is somewhere inside this circle. -1 when the host does not
	// say, which in practice no host does.
	//
	// It is not an error bar to be ignored. 5 metres is a GPS fix outdoors,
	// 50 is a fix through a roof, 2000 is a guess from the cell tower or the
	// IP address, and the last one is what a desktop browser reports while
	// looking exactly like the first to any code that reads only Lat and Lng.
	Accuracy float64

	// Altitude is metres above the WGS-84 ellipsoid, and HasAltitude says
	// whether the number is real. 0 is a perfectly good altitude — it is most
	// of the world's coastline — which is why the bool exists rather than a
	// sentinel, exactly as Heading.HasTrue does one file over.
	//
	// Vertical accuracy is deliberately not carried. It is reported by two of
	// the three hosts, it is a different and much larger number than the
	// horizontal one, and nothing has asked for it; a field no screen reads is
	// three hosts remembering to fill it in for nothing.
	Altitude    float64
	HasAltitude bool

	// Available reports whether this device can produce a fix. False before
	// the first event, and false after a refusal or a hardware failure; see
	// Received for the difference between "no" and "not yet".
	//
	// It is the best answer anyone has rather than a guarantee: while the
	// sensor is running and has not reported yet — Active with Received false,
	// which is what LocationAcquiring puts the record back into — it is true,
	// because a sensor that accepted the start is one that can try.
	Available bool

	// Received is true once any location event has arrived. A first fix can
	// take tens of seconds on cold GPS, so this is the flag that separates
	// "still acquiring" — which is a spinner, and a long one — from "this
	// device will never tell you", which is a different screen.
	//
	// Reset to false when a run begins, which is the half of it that took a
	// second emulator run to find: a refused start that is later granted
	// re-arms on both natives, and without the reset the record still carried
	// the refusal all the way to the first fix. Active && !Received is the
	// acquiring state, and LocationAcquiring is how a host gets back to it.
	Received bool

	// Active is true while the sensor is running, which is core's own
	// reference count rather than the host's word: it flips on the Start call
	// rather than a round trip later.
	Active bool

	// Error is the host's message when it could not start or keep the sensor:
	// a permission refused, location services switched off system-wide, a
	// browser with no geolocation. Set alongside Available: false, and cleared
	// whenever a run begins — the reason a previous attempt failed is not a
	// statement about the one now running.
	Error string
}
```

Location is one position fix.

<small>[core/location.go:88](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L88)</small>

#### func CurrentLocation

```go
func CurrentLocation() Location
```

CurrentLocation returns the last fix, exactly as it arrived — the notification filter does not apply here. Safe from any goroutine.

<small>[core/location.go:278](https://github.com/rohanthewiz/grmob/blob/master/core/location.go#L278)</small>

### type NotificationAlarm

```go
type NotificationAlarm struct {
	// Snooze is how long the system's Snooze button silences the alarm for.
	// Zero leaves the button off, so Stop is the only answer.
	Snooze time.Duration

	// RingFor is how long the alarm rings unanswered before it stops by
	// itself, on Android; zero means 10 minutes there. AlarmKit has no such
	// setting, so on iOS the system decides how long an alarm rings.
	RingFor time.Duration
}
```

NotificationAlarm is how an alarm-style notification behaves once it rings. Both lengths are rounded to whole seconds on the wire; neither host can time anything finer.

<small>[core/notifications.go:165](https://github.com/rohanthewiz/grmob/blob/master/core/notifications.go#L165)</small>

### type Photo

```go
type Photo struct {
	// Status says how the request ended. Everything below is meaningful only
	// when it is PhotoTaken, except Error.
	Status PhotoStatus
	// Src is a source core.Image draws: a file:// URL on the natives, a data:
	// URI in the browser.
	Src string
	// Path is the picture's file on the natives, readable with the os
	// package; empty in the browser, which has no file to name.
	Path string
	// MimeType is the picture's media type: image/jpeg from every native, and
	// whatever the browser read the file as (image/jpeg from a phone camera,
	// anything a desktop file chooser offered).
	MimeType string
	// Width and Height are the picture's size in pixels as it is displayed
	// (upright). 0 when the host could not read them.
	Width, Height int
	// Error is the host's explanation for PhotoFailed ("busy", or a platform
	// message), and empty otherwise.
	Error string
}
```

Photo is the answer to one TakePhoto.

<small>[core/photo.go:177](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L177)</small>

#### func (Photo) Bytes

```go
func (p Photo) Bytes() ([]byte, error)
```

Bytes returns the picture's encoded contents (a JPEG, usually) on every host: the file at Path on the natives, the decoded data: URI in the browser. It reads on the caller's goroutine, and a full-size picture is several megabytes, so a caller in a render or event handler that does not need the bytes at once is better off reading them in a goroutine of its own.

<small>[core/photo.go:212](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L212)</small>

#### func (Photo) OK

```go
func (p Photo) OK() bool
```

OK reports whether a picture was taken and kept.

<small>[core/photo.go:200](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L200)</small>

### type PhotoOptions

```go
type PhotoOptions struct {
	// Facing is the camera to open with. A hint, not a demand: iOS honours
	// it whenever the device has that camera; Android passes it to the camera
	// app through the extras most camera apps read, and one that reads none
	// opens with its own last choice; a browser is asked through the capture
	// attribute, which says no more than "the camera" to Chrome on Android
	// (there too the camera app opens with its last choice), and a desktop
	// one has only a file chooser. The person can switch cameras in every
	// system camera UI anyway. Empty means CameraRear.
	Facing CameraFacing
	// MaxSize caps the longer edge of the picture, in pixels. The host scales
	// down (never up), rotates upright and re-encodes as JPEG. 0, or a
	// negative number, keeps the picture as taken. See the file comment.
	MaxSize int
}
```

PhotoOptions tunes one TakePhoto. The zero value is the rear camera at the picture's own size.

<small>[core/photo.go:160](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L160)</small>

### type PhotoStatus

```go
type PhotoStatus string
```

PhotoStatus says how a TakePhoto request ended. Exactly one of these arrives per request.

<small>[core/photo.go:113](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L113)</small>

```go
const (
	// PhotoTaken: the person took a picture and kept it. Src is set.
	PhotoTaken PhotoStatus = "taken"
	// PhotoCancelled: the camera was shown and the person backed out. Not an
	// error, and nothing to tell them about.
	PhotoCancelled PhotoStatus = "cancelled"
	// PhotoDenied: the person (or a device policy) refused the app the camera.
	// permission.Camera explains where; an app usually offers to open the
	// settings.
	PhotoDenied PhotoStatus = "denied"
	// PhotoUnavailable: there is no camera to show — a device without one,
	// the iOS Simulator, a camera another app holds exclusively, or no host
	// registered at all (a headless test, htmlout). The app should not offer
	// the action again until something changes.
	PhotoUnavailable PhotoStatus = "unavailable"
	// PhotoFailed: anything else went wrong — the picture could not be
	// written or decoded, or another TakePhoto was still showing ("busy").
	// Photo.Error carries the host's message.
	PhotoFailed PhotoStatus = "failed"
)
```

#### func PhotoStatuses

```go
func PhotoStatuses() []PhotoStatus
```

PhotoStatuses lists every PhotoStatus, for tests and for the census that holds each host to the vocabulary (mobile/verify, wasm/verify).

<small>[core/photo.go:138](https://github.com/rohanthewiz/grmob/blob/master/core/photo.go#L138)</small>

### type Posture

```go
type Posture string
```

Posture names the two half-opened shapes a layout designs for, derived from FoldState and FoldOrientation rather than reported, because every platform reports the two underlying facts and none reports these words.

<small>[core/window.go:121](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L121)</small>

```go
const (
	// PostureNormal is everything that is not half-opened: a phone, a
	// tablet, a foldable fully open or fully closed.
	PostureNormal Posture = "normal"
	// PostureTabletop is half-opened with a horizontal hinge — the device
	// stands like a small laptop. Content goes above the hinge, controls
	// below it.
	PostureTabletop Posture = "tabletop"
	// PostureBook is half-opened with a vertical hinge — held like an open
	// book. Two pages, one each side.
	PostureBook Posture = "book"
)
```

### type Region

```go
type Region struct {
	// Lat and Lng are the centre of the view, in degrees, WGS-84.
	Lat, Lng float64

	// Zoom is the slippy-tile zoom level every one of these engines speaks: 0
	// is the whole world, 19 is a building. Fractional values are allowed and
	// meaningful — a pinch lands between levels, and the hosts report what the
	// user actually reached rather than rounding it.
	//
	// A zero Zoom means DefaultMapZoom rather than "the whole world", which is
	// the one legitimate value this type spends on a default. It is the same
	// trade comps.StaticMap.Zoom makes and for the same reason: a map with
	// no zoom stated is a map somebody forgot to scale, and the world is never
	// what they meant.
	Zoom float64
}
```

Region is a place and a scale: where a map is looking and how closely.

One struct rather than three floats at every call site, and the same struct in both directions — MapView takes one and OnRegionChange hands one back, so an app that echoes the user's pan into its own state is storing the type it renders from. Two types here (a "MapRegion" in and a "RegionChange" out) would differ in nothing and convert at every seam.

<small>[core/mapview.go:157](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L157)</small>

#### func ParseRegion

```go
func ParseRegion(s string) (Region, bool)
```

ParseRegion reads a host's "lat,lng,zoom" payload. The bool is false for anything that does not parse, and a caller must not substitute zeros: see OnRegionChange.

Exported because all three hosts format this string and a test in each harness has to read one back. Keeping the parse in one place is also what makes the wire format a single fact rather than three.

<small>[core/mapview.go:359](https://github.com/rohanthewiz/grmob/blob/master/core/mapview.go#L359)</small>

### type SafeInsets

```go
type SafeInsets struct {
	Top, Bottom, Left, Right float64
}
```

SafeInsets is how far in from each window edge the content area starts: the status bar, the navigation bar or home indicator, and the display cutout. A browser reports none (see the table below).

#### Why the record has it when SafeArea already handles it

core.SafeArea insets a subtree, and that covers the ordinary case completely — a screen does not need to know the numbers to keep its content out from under the bars, and comps.Screen builds one so most apps never think about it. What a subtree cannot do is answer a question about \*position\*, and a foldable asks one: comps.TwoPane aligns its split with a hinge reported in window coordinates, so a TwoPane that starts below the status bar has to subtract that bar's height to find the hinge in its own coordinates. That is TwoPane.Origin, and Top is the value it wants.

	window top ─────────────────────  y = 0      ← fold bounds are measured here
	  status bar        Insets.Top
	content top ─────────────────────  y = Insets.Top   ← a SafeArea's child starts here

The same numbers answer "how tall is the bar I am drawing my own colour behind" and "may I put a control this close to the home indicator", which are the other two reasons an app reaches for them.

#### What each host can report

	Android   WindowInsets.safeDrawing minus the IME, in dp — the same
	          insets the SafeArea node applies, so the two agree
	iOS       the key window's safeAreaInsets (UIKit), in points. Not the
	          size reader's proxy: that reader ignores the safe area to
	          measure the whole window, which zeroes the insets it would
	          report, and every iOS report said zero until N-103
	Browser   zero: there is no JS reading of env(safe-area-inset-*), and a
	          page in a normal browser window has no system bars anyway

The browser's zero is wrong in one case: a page drawn behind a notch or a home indicator (viewport-fit=cover, as an installed PWA usually is), where the bars do cover it. The numbers exist there only as CSS env() values, and reading them back would cost a probe element and a getComputedStyle — a forced layout — on every report. A non-goal (N-061), not a gap: the page that opts into cover owns its HTML, and keeping its content clear is one CSS padding of env(safe-area-inset-\*) on the element that hosts the app, with no number crossing into Go. The reasoning also sits beside the report in wasm/grmob-runtime.js (windowMetrics).

Left and Right are physical edges, not leading and trailing: a cutout is where it is whatever the writing direction is, and the fold bounds beside them are physical too.

<small>[core/window.go:189](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L189)</small>

### type SizeClass

```go
type SizeClass string
```

SizeClass buckets a window dimension into Material's three window size classes. The buckets, not the raw width, are what a layout should branch on: a Z Fold's inner screen and a small tablet differ by 100dp and want the same layout, and a breakpoint shared across apps is one users learn.

<small>[core/window.go:72](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L72)</small>

```go
const (
	// SizeCompact is a phone held upright, or a folded foldable.
	SizeCompact SizeClass = "compact"
	// SizeMedium is an unfolded book-style foldable or a small tablet
	// upright: room for a list beside a narrow detail, not for three panes.
	SizeMedium SizeClass = "medium"
	// SizeExpanded is a tablet in landscape, a desktop browser, or a
	// foldable unfolded in landscape.
	SizeExpanded SizeClass = "expanded"
)
```

### type Window

```go
type Window struct {
	// Width and Height are the window's size in layout units (see the file
	// comment). Zero before the host reports.
	Width, Height float64

	// HasFold reports whether a fold crosses the window. A foldable that is
	// folded shut reports none — the outer screen is a plain phone — and so
	// does an app in a split-screen half that the hinge does not cross.
	//
	// A bool beside a value rather than a *Fold so that Window stays
	// comparable with ==, which is what lets the record dedupe repeats.
	HasFold bool
	Fold    Fold

	// Insets is the content area's distance from each window edge. Zero
	// before the host reports, and zero from a host that has no such
	// concept, which reads the same as "the whole window is usable" — the
	// right answer in both cases.
	//
	// A plain four-float struct rather than a pointer or a bool-and-value
	// pair for the same reason HasFold is a bool: Window must stay
	// comparable with ==, which is what lets the record dedupe repeats.
	Insets SafeInsets

	// ColorScheme is the system's light or dark mode, or empty from a host
	// that does not report one. See ColorScheme.
	ColorScheme ColorScheme

	// KeyboardUp reports whether the software keyboard is on screen. False
	// before a report, and always false from a browser or a shell older
	// than the field. See "The keyboard" above.
	KeyboardUp bool

	// Received is true once any host has reported. Before that the size is
	// unknown rather than zero, and WidthClass answers compact — a phone is
	// the safest layout to draw into a window of unknown size.
	Received bool
}
```

Window is the last report of the app window's size and fold.

#### The keyboard

KeyboardUp is there because focus and the keyboard are two facts, and an app that has only the first gets one case wrong. A field that takes focus brings the keyboard up, but Android's Back and the keyboard's own hide key put it away \*without\* taking focus from the field: the caret stays. A layout that gives the keyboard room while a field is focused (OnFocus / OnBlur) then keeps that room with no keyboard in it, until focus leaves some other way.

It is a bool and not a height on purpose. Laying out around the keyboard is KeyboardAware's job, and the natives do it a frame at a time as the keyboard slides; a Go layout sized from a reported height would trail that animation by a bridge round trip. A height would also change on every frame of the slide on Android, each one a window report and a render pass, where a bool changes twice per show and hide and dedupes like the rest of the record. What a Go layout decides from the keyboard is an arrangement ("step the tabletop split aside while it is up"), and that needs only up or down.

	Android   WindowInsetsCompat.isVisible(ime) on the root view, read with
	          the insets on every layout pass (an IME showing or hiding
	          is one). A floating keyboard counts as up; a hardware keyboard
	          with the soft one suppressed does not
	iOS       UIKit's keyboardWillShow and keyboardWillHide
	          notifications. An iPad's shortcut bar over a hardware
	          keyboard is announced as a show, and counts as up
	Browser   always false. A page cannot tell its software keyboard from a
	          viewport resize without the VirtualKeyboard API's opt-in,
	          which changes how the page itself lays out, and KeyboardAware
	          does nothing there either

A shell built before the field sends no "keyboard" key, which decodes as false, the browser's answer. So false alone does not mean the host can see a keyboard: an app that needs "down" rather than "not reported" waits until it has seen KeyboardUp true once, which proves the host reports it.

<small>[core/window.go:302](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L302)</small>

#### func CurrentWindow

```go
func CurrentWindow() Window
```

CurrentWindow reports the last window the host announced; the zero Window (Received false) until it has announced one.

<small>[core/window.go:408](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L408)</small>

#### func (Window) Dark

```go
func (w Window) Dark() bool
```

Dark reports whether the host says the system is in dark mode. False before a report and from a host that sends no scheme.

<small>[core/window.go:380](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L380)</small>

#### func (Window) HeightClass

```go
func (w Window) HeightClass() SizeClass
```

HeightClass is the window's height bucketed into a SizeClass. Most layouts only need WidthClass; height is what tells a landscape phone (compact height) from a tablet in landscape, which a bottom sheet or a video player cares about.

<small>[core/window.go:357](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L357)</small>

#### func (Window) Posture

```go
func (w Window) Posture() Posture
```

Posture derives the named posture from the fold. See Posture's constants.

<small>[core/window.go:368](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L368)</small>

#### func (Window) SeparatingFold

```go
func (w Window) SeparatingFold() (Fold, bool)
```

SeparatingFold returns the fold when content should be laid out around it, which is the one question a two-pane layout asks. A non-separating fold (a flat, continuous panel) is reported as none, since there is nothing to avoid.

<small>[core/window.go:388](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L388)</small>

#### func (Window) WidthClass

```go
func (w Window) WidthClass() SizeClass
```

WidthClass is the window's width bucketed into a SizeClass. See the breakpoint constants above.

<small>[core/window.go:343](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L343)</small>

### type WindowRect

```go
type WindowRect struct {
	X, Y, Width, Height float64
}
```

WindowRect is an axis-aligned rectangle in window coordinates. Not "Rect": that name is the canvas shape constructor (canvas.go).

<small>[core/window.go:138](https://github.com/rohanthewiz/grmob/blob/master/core/window.go#L138)</small>

