import XCTest

/// core.OnSwipe on SwiftUI (N-122), through lesson 4.41's Gallery.
///
/// The stage carries the swipe (GrMobSwipe in Renderer.swift: a UIKit pan
/// that recognizes simultaneously, on iOS 18 and later) and, over the cards,
/// three hidden tap zones: the leading quarter steps back, the trailing
/// quarter steps forward, and the middle flips, with a long press there
/// zooming. What GrMobSwipe's doc could only reason about is measured here:
///
///	  a swipe that starts on a zone       steps once and is not also a tap
///	  a vertical drag over the card       scrolls the page, steps nothing
///	                                      (it did not before N-168)
///	  a long press in the middle zone     still zooms
///	  a swipe that starts on a Button     steps; the Button's tap is not fired
///	  (the back face's ⟲ "Show picture")  and a plain tap on it still works
///	  right to left                       a finger moving right is "leading"
///
/// The zones are AccessibilityHidden, so they are found by geometry: the
/// first card's picture (named by its Alt) gives the stage's frame, and every
/// card's picture sits in that same frame. The state is read from the
/// lesson's "OnChange saw: card N of 5[, flipped][, zoomed]" readout, which
/// is Go's own record of each change, so a tap that fired alongside a swipe
/// would show as a flip or as a second step.
///
/// Screenshots go to GRMOB_SHOT_DIR as in TutorialNativeFloorsUITests.
final class TutorialGallerySwipeUITests: XCTestCase {

    private let firstAlt = "A river winding through a green valley under cliffs"

    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    private func shot(_ app: XCUIApplication, _ name: String) {
        let png = app.screenshot().pngRepresentation
        let attachment = XCTAttachment(data: png, uniformTypeIdentifier: "public.png")
        attachment.name = name
        attachment.lifetime = .keepAlways
        add(attachment)
        if let dir = ProcessInfo.processInfo.environment["GRMOB_SHOT_DIR"], !dir.isEmpty {
            try? png.write(to: URL(fileURLWithPath: dir).appendingPathComponent(name + ".png"))
        }
    }

    private func readout(_ app: XCUIApplication) -> XCUIElement {
        app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "OnChange saw:")).firstMatch
    }

    /// Waits up to two seconds for the readout to read exactly `want`, and
    /// fails naming what it read instead. Exact, so "card 2 of 5" also
    /// asserts that the card was not flipped or zoomed on the way.
    private func expectReadout(_ app: XCUIApplication, _ want: String, _ why: String,
                               file: StaticString = #filePath, line: UInt = #line) {
        let full = "OnChange saw: " + want
        let deadline = Date().addingTimeInterval(2)
        while readout(app).label != full && Date() < deadline {
            RunLoop.current.run(until: Date().addingTimeInterval(0.1))
        }
        XCTAssertEqual(readout(app).label, full, why, file: file, line: line)
    }

    /// Opens 4.41 and scrolls until the whole stage and the readout are on
    /// screen. Returns the stage's frame.
    ///
    /// The picture gives its top and height but not its sides: a filled
    /// image's accessibility frame is the scaled bitmap, 426pt wide at
    /// x = -12 on a 402pt iPhone, not the box that clips it. The nav row
    /// under the stage spans the gallery's width with Previous and Next at
    /// its two ends, so their outer edges are the stage's sides in either
    /// layout direction.
    private func openGallery(_ app: XCUIApplication, _ name: String) -> CGRect {
        app.open(URL(string: "grmob://lesson/4.41")!)
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "4.41"))
            .firstMatch.waitForExistence(timeout: 10), "lesson 4.41 did not open")
        let picture = app.images[firstAlt]
        let window = app.windows.firstMatch.frame
        // Down the page until the readout under the stage is hittable, then
        // back a little while the picture's top is under the top bar. Slow
        // swipes, as TutorialShareSheetUITests uses, so the page does not
        // fling far past the stage.
        var swipes = 0
        while !(readout(app).exists && readout(app).isHittable) && swipes < 25 {
            // From the upper part of the window: a drag that starts on the
            // stage is the very thing testAVerticalDragOverTheCardScrollsThePage
            // measures, and app.swipeUp starts at the centre, where the stage
            // settles.
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.3))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -180)),
                       withVelocity: .slow, thenHoldForDuration: 0.2)
            swipes += 1
        }
        var backs = 0
        while picture.exists && picture.frame.minY < window.minY + 100 && backs < 6 {
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.05, dy: 0.3))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: 120)),
                       withVelocity: .slow, thenHoldForDuration: 0.3)
            backs += 1
        }
        shot(app, "i_4.41_opened_\(name)")
        XCTAssertTrue(picture.exists, "the first card's picture is not in the tree")
        XCTAssertTrue(readout(app).isHittable, "the readout never came on screen")
        expectReadout(app, "card 1 of 5", "the gallery did not open on its first card")
        let prev = app.buttons["Previous"].frame, next = app.buttons["Next"].frame
        let minX = min(prev.minX, next.minX), maxX = max(prev.maxX, next.maxX)
        return CGRect(x: minX, y: picture.frame.minY, width: maxX - minX, height: picture.frame.height)
    }

    /// A point in the stage, as fractions of its frame.
    private func at(_ app: XCUIApplication, _ stage: CGRect, _ fx: CGFloat, _ fy: CGFloat) -> XCUICoordinate {
        app.coordinate(withNormalizedOffset: .zero)
            .withOffset(CGVector(dx: stage.minX + stage.width * fx, dy: stage.minY + stage.height * fy))
    }

    /// A quick horizontal drag from fx to tx across the stage, at 40% of its
    /// height (above the caption strip). The press before the move is short
    /// enough that no long press can start.
    private func drag(_ app: XCUIApplication, _ stage: CGRect, from fx: CGFloat, to tx: CGFloat) {
        at(app, stage, fx, 0.4).press(forDuration: 0.05, thenDragTo: at(app, stage, tx, 0.4),
                                      withVelocity: .fast, thenHoldForDuration: 0)
    }

    func testASwipeThatStartsOnATapZoneStepsOnceAndIsNoTap() throws {
        let app = XCUIApplication()
        app.launch()
        let stage = openGallery(app, "zones")

        // From the middle zone, whose tap flips: a step, and no flip.
        drag(app, stage, from: 0.5, to: 0.1)
        expectReadout(app, "card 2 of 5", "a leftward swipe from the middle zone should step forward without flipping")

        // From the trailing zone, whose tap steps forward too: one step, not
        // the swipe's and the tap's.
        drag(app, stage, from: 0.9, to: 0.3)
        expectReadout(app, "card 3 of 5", "a swipe from the trailing zone should step once")

        // From the leading zone, the finger moving right: back one.
        drag(app, stage, from: 0.1, to: 0.8)
        expectReadout(app, "card 2 of 5", "a rightward swipe from the leading zone should step back once")
        shot(app, "i_4.41_swipe_steps")

        // A press that did not travel is still a tap on its zone.
        at(app, stage, 0.5, 0.4).tap()
        expectReadout(app, "card 2 of 5, flipped", "a tap in the middle zone should still flip")
    }

    /// N-168's regression test. Before GrMobSwipePan, the same 100pt drag
    /// that scrolled the page by 90pt from the prose under the gallery
    /// scrolled it by 0 from anywhere on the stage, up or down: the swipe's
    /// simultaneous DragGesture held the ScrollView's pan on iOS 18 and
    /// later. The pan recognizes simultaneously with it instead.
    func testAVerticalDragOverTheCardScrollsThePage() throws {
        let app = XCUIApplication()
        app.launch()
        let stage = openGallery(app, "vertical")
        let before = readout(app).frame.minY
        shot(app, "i_4.41_vertical_before")

        at(app, stage, 0.5, 0.6).press(forDuration: 0.05, thenDragTo: at(app, stage, 0.5, 0.0),
                                       withVelocity: .slow, thenHoldForDuration: 0.2)
        RunLoop.current.run(until: Date().addingTimeInterval(1))
        shot(app, "i_4.41_vertical_after")
        let moved = before - readout(app).frame.minY
        XCTAssertGreaterThan(moved, stage.height * 0.3,
                             "a vertical drag over the card should scroll the page (moved \(moved)pt)")
        expectReadout(app, "card 1 of 5", "a vertical drag should neither step, flip nor zoom")
    }

    func testALongPressInTheMiddleZoneZooms() throws {
        let app = XCUIApplication()
        app.launch()
        let stage = openGallery(app, "longpress")

        at(app, stage, 0.5, 0.4).press(forDuration: 1.0)
        expectReadout(app, "card 1 of 5, zoomed", "a long press in the middle zone should zoom in place")
        shot(app, "i_4.41_long_press_zoomed")
    }

    func testASwipeThatStartsOnAButtonStepsAndTheButtonStillTaps() throws {
        let app = XCUIApplication()
        app.launch()
        let stage = openGallery(app, "button")

        // While flipped the zones are not displayed, so the back face's own
        // ⟲ Button is what a press on its corner meets.
        app.buttons["Details"].tap()
        expectReadout(app, "card 1 of 5, flipped", "Details should flip the first card")
        let turn = app.buttons["Show picture"]
        XCTAssertTrue(turn.waitForExistence(timeout: 2), "the back face has no Show picture button")
        XCTAssertTrue(stage.contains(CGPoint(x: turn.frame.midX, y: turn.frame.midY)),
                      "the Show picture button is not on the stage")

        // A leftward swipe from the Button: the stage steps (to card 2's
        // front, as every step shows a front). Had the Button also fired,
        // the readout would still say card 2, so the Button is checked
        // separately below; what this pins is that the swipe reaches the
        // stage although it began on a control that tracks its own touch.
        let start = app.coordinate(withNormalizedOffset: .zero)
            .withOffset(CGVector(dx: turn.frame.midX, dy: turn.frame.midY))
        start.press(forDuration: 0.05, thenDragTo: start.withOffset(CGVector(dx: -stage.width * 0.6, dy: 0)),
                    withVelocity: .fast, thenHoldForDuration: 0)
        expectReadout(app, "card 2 of 5", "a swipe that starts on the back's button should step")

        // And the Button still answers a plain tap.
        app.buttons["Details"].tap()
        expectReadout(app, "card 2 of 5, flipped", "Details should flip the second card")
        let turn2 = app.buttons["Show picture"]
        XCTAssertTrue(turn2.waitForExistence(timeout: 2), "the second card's back has no Show picture button")
        turn2.tap()
        expectReadout(app, "card 2 of 5", "a tap on Show picture should turn the card back")
    }

    /// N-113: the Turn flip on SwiftUI, in the real app. GrMobTurn's matrix,
    /// its direction under RTL and its vanishing back are measured headless
    /// by ios/verify's turn.swift; this is the part only the app can show.
    /// At rest each card's back is the top layer of its ZStack, turned to
    /// -180 and hidden, so a back that failed to vanish would cover the
    /// picture with its own mirror image: the first shot would show no
    /// picture. Then the turn over and back, by the named controls.
    func testTheTurnFlipShowsOneFaceAtATime() throws {
        let app = XCUIApplication()
        app.launch()
        _ = openGallery(app, "turn")

        // The Flip control is above the stage; back up the page to it.
        let turn = app.buttons["Turn"]
        var ups = 0
        while !(turn.exists && turn.isHittable) && ups < 8 {
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.05, dy: 0.3))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: 160)),
                       withVelocity: .slow, thenHoldForDuration: 0.3)
            ups += 1
        }
        XCTAssertTrue(turn.isHittable, "the Flip control's Turn segment never came on screen")
        turn.tap()
        let details = app.buttons["Details"]
        var downs = 0
        while !(details.exists && details.isHittable && readout(app).isHittable) && downs < 8 {
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.05, dy: 0.5))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -160)),
                       withVelocity: .slow, thenHoldForDuration: 0.3)
            downs += 1
        }
        shot(app, "i_4.41_turn_front")
        XCTAssertTrue(app.images[firstAlt].exists, "the front's picture is not showing under Turn")

        details.tap()
        expectReadout(app, "card 1 of 5, flipped", "Details should turn the card over")
        let showPicture = app.buttons["Show picture"]
        XCTAssertTrue(showPicture.waitForExistence(timeout: 2), "the back never came round")
        // Not asserted: that the turned-away front leaves the accessibility
        // tree. XCUITest lists everything under the Gallery's labelled group,
        // hidden or not, so its picture is found here with or without N-171's
        // fix; see TutorialHiddenSubtreeUITests for what was measured instead.
        shot(app, "i_4.41_turn_back")

        showPicture.tap()
        expectReadout(app, "card 1 of 5", "Show picture should turn the card back")
        XCTAssertTrue(app.images[firstAlt].waitForExistence(timeout: 2), "the front never came back")
        shot(app, "i_4.41_turn_front_again")
    }

    func testRightToLeftAFingerMovingRightIsNext() throws {
        let app = XCUIApplication()
        // The tutorial ships no Arabic localization, so the language alone
        // does not flip it; the two writing-direction defaults do.
        app.launchArguments += ["-AppleLanguages", "(ar)", "-AppleTextDirection", "YES",
                                "-NSForceRightToLeftWritingDirection", "YES"]
        app.launch()
        let stage = openGallery(app, "rtl")

        drag(app, stage, from: 0.2, to: 0.9)
        expectReadout(app, "card 2 of 5", "under RTL a finger moving right should go to the next card")
        drag(app, stage, from: 0.8, to: 0.1)
        expectReadout(app, "card 1 of 5", "under RTL a finger moving left should go back")

        // The zones mirror with the row: the left quarter is the trailing
        // one under RTL, so a tap there steps forward.
        at(app, stage, 0.1, 0.4).tap()
        expectReadout(app, "card 2 of 5", "under RTL the left quarter should step forward")
        at(app, stage, 0.9, 0.4).tap()
        expectReadout(app, "card 1 of 5", "under RTL the right quarter should step back")
        shot(app, "i_4.41_rtl_swipe")
    }
}
