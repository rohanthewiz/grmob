import XCTest

/// Tutorial checks of two native-only mappings that no host-side harness can
/// reach, because both are about what UIKit's accessibility tree ends up
/// holding after SwiftUI lays the view out.
///
/// - core.CurrentDate: the today cell of lesson 4.9's calendar is named with
///   the platform's word for today after the day. The label, and not the
///   accessibility value: this test first asserted the value and read it
///   empty, because the cell stays an accessibility container (see
///   grMobCurrentLabel in GrMobStyle.swift).
///   The same cell is one accessibility element with no Button inside it:
///   the tap's button trait used to be applied inside the label's combine and
///   reached the numeral, which made the cell a container of buttons (see
///   GrMobGestureAccessibility in GrMobStyle.swift).
/// - core.MinWidth: the rich-text link prompt (comps.RichTextEditor's 280pt
///   floor) is at least that wide on a phone, measured through its labelled
///   field, which stretches across it. On iOS the prompt is a sheet, so the
///   floor holds rather than binds.
/// - core.MinWidth("40%"): lesson 1.4's box A, floored at 40% of its row. A
///   Row resolves that floor itself (GrMobFlexSolver.percentFloors): before
///   it did, A kept its content width on this simulator.
/// - core.MaxWidth("100%") over a points Width: lesson 4.11's
///   comps.StaticMap takes its 306pt column rather than drawing its 320pt
///   request past it (grMobDimension's `relativeCap`).
/// - A nested Scroll with a Height: lesson 1.5's short Scroll keeps its
///   160pt, which the web once collapsed to its border.
/// - comps.Avatar's FlexShrink(0): lessons 4.3 and 1.1 draw their discs at
///   the stated size beside text that wraps.
///
/// Screenshots are attached to the result, and also written to
/// GRMOB_SHOT_DIR when the runner is given one
/// (`TEST_RUNNER_GRMOB_SHOT_DIR=/some/dir xcodebuild test …`), for the
/// by-eye half of a layout check.
final class TutorialNativeFloorsUITests: XCTestCase {

    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    private func text(_ app: XCUIApplication, beginningWith prefix: String) -> XCUIElement {
        app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", prefix)).firstMatch
    }

    private func scroll(_ app: XCUIApplication, to element: XCUIElement, max: Int = 40) {
        var swipes = 0
        while !(element.exists && element.isHittable) && swipes < max {
            app.swipeUp(velocity: .slow)
            swipes += 1
        }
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

    func testTodayIsSpokenAfterTheDayInItsCellsName() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.9")!)
        XCTAssertTrue(text(app, beginningWith: "4.9").waitForExistence(timeout: 10), "lesson 4.9 did not open")

        // The same question grMobTodayWord asks, in the same locale.
        let formatter = RelativeDateTimeFormatter()
        formatter.dateTimeStyle = .named
        formatter.locale = .autoupdatingCurrent
        let today = formatter.localizedString(from: DateComponents(day: 0))

        // Lesson 4.9 pins today to Wednesday 11 March 2026, and
        // comps.Calendar names a day "Monday, January 2, 2006".
        let cell = app.descendants(matching: .any)
            .matching(NSPredicate(format: "label == %@", "Wednesday, March 11, 2026, " + today)).firstMatch
        scroll(app, to: cell)
        XCTAssertTrue(cell.exists, "no element is named \"Wednesday, March 11, 2026, \(today)\": the today cell does not speak the platform's word")
        // Before GrMobGestureAccessibility this read two Buttons: "11" and an
        // unlabelled 0×0 one.
        XCTAssertEqual(cell.descendants(matching: .button).count, 0,
                       "the today cell holds buttons of its own, so VoiceOver can stop inside it: \(cell.debugDescription)")
        shot(app, "i_4.9")
    }

    /// Lesson 1.4's demo row, before and after its MinWidth("40%") toggle.
    ///
    /// The boxes are unlabelled Columns with nothing to say, so XCUITest has
    /// no element for a box, only for its letter, and a letter's frame is the
    /// letter's own (12pt for A). Until N-174 each letter reported its whole
    /// box: SwiftUI folded the box, which stated empty accessibility
    /// modifiers, into its one visible element. A quiet box states none.
    ///
    /// So the boxes are read off the letters, through two facts the lesson
    /// fixes rather than the theme: demoBox's padding (A 10pt, B 18pt, from
    /// `Padding(10 + extraPad)`), and A's letter staying centred in its box
    /// (`Align(AlignCenter)`, the lesson's own promise):
    ///
    /// ```
    ///   A's leading edge   L = aBefore.minX - 10       an unfloored box hugs
    ///                                                  its letter, so the
    ///                                                  letter sits one
    ///                                                  padding in; the row is
    ///                                                  start-justified, so L
    ///                                                  holds after the toggle
    ///   A's width after    W = 2 × (aAfter.midX - L)   the letter is centred
    ///   B's leading edge   bAfter.minX - 18            B is unfloored too
    ///   the row after      B's edge == L + W + 8       the row's gap
    /// ```
    ///
    /// The last line also checks the centring: an off-centre letter gives a
    /// W that does not put B one gap after A.
    ///
    /// The 40% is of the row's content width, which is the window less the
    /// page, panel and row insets on each side (32, 14 and 8pt). Loosely,
    /// because those insets are the theme's: the check is that the floor
    /// binds, not that the theme kept its numbers.
    func testAPercentageMinWidthFloorsTheBox() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/1.4")!)
        XCTAssertTrue(text(app, beginningWith: "1.4").waitForExistence(timeout: 10), "lesson 1.4 did not open")

        let toggle = app.descendants(matching: .any)
            .matching(NSPredicate(format: "label BEGINSWITH %@", "MinWidth(")).firstMatch
        scroll(app, to: toggle)
        XCTAssertTrue(toggle.isHittable, "the MinWidth toggle never came on screen")
        let a = app.staticTexts["A"]
        let b = app.staticTexts["B"]
        XCTAssertTrue(a.exists && b.exists, "the demo row's A and B labels are missing")
        // demoBox's padding: Padding(10 + extraPad), extraPad 0 for A, 8 for B.
        let padA: CGFloat = 10, padB: CGFloat = 18
        let aBefore = a.frame
        let leading = aBefore.minX - padA
        let widthBefore = aBefore.width + 2 * padA
        shot(app, "i_1.4")

        toggle.tap()
        sleep(1)
        shot(app, "i_1.4_floor")
        let aAfter = a.frame
        let width = 2 * (aAfter.midX - leading)
        let rowWidth = app.windows.firstMatch.frame.width - 2 * (32 + 14 + 8)
        XCTAssertGreaterThan(width, widthBefore + 40,
                             "A did not widen: its 40% floor did not bind (letter \(aBefore) → \(aAfter))")
        XCTAssertGreaterThanOrEqual(width, rowWidth * 0.4 - 12,
                                    "A is \(width)pt wide, under 40% of a row of about \(rowWidth)pt")
        XCTAssertEqual(b.frame.minX - padB, leading + width + 8, accuracy: 1,
                       "B does not start one gap after the floored A: the row placed A's floor without making "
                       + "room for it, or A's letter is off its box's centre (B's letter at \(b.frame.minX))")
    }

    func testTheLinkPromptKeepsItsMinimumWidth() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.14")!)
        XCTAssertTrue(text(app, beginningWith: "4.14").waitForExistence(timeout: 10), "lesson 4.14 did not open")

        let add = app.buttons["Add link"]
        scroll(app, to: add, max: 10)
        XCTAssertTrue(add.isHittable, "the editor's Add link button never came on screen")
        shot(app, "i_4.14")
        // The link action is disabled until the editor holds a caret, so the
        // document is focused first.
        let editor = app.textViews.firstMatch
        XCTAssertTrue(editor.exists, "the rich-text editor has no text view")
        editor.tap()
        XCTAssertTrue(add.isEnabled, "Add link stayed disabled with a caret in the editor")
        add.tap()
        sleep(1)
        shot(app, "i_4.14_link")

        // core.AccessibilityLabel on a core.Input names the text field itself.
        // It used to name a SwiftUI element wrapped round the field, with the
        // field inside carrying only its placeholder, and this query looked
        // for that wrapper; see GrMobTextField.boxStyle.
        let field = app.textFields["Link address"]
        XCTAssertTrue(field.waitForExistence(timeout: 5), "the link prompt did not open")
        // The prompt's Column is floored at 280pt and padded by the theme's
        // MD step on both sides; the field stretches across what is left, so
        // anything under 240pt means the floor did not bind.
        XCTAssertGreaterThanOrEqual(field.frame.width, 240,
                                    "the link prompt is narrower than its 280pt MinWidth allows")
    }

    /// comps.StaticMap states Width 320px with MaxWidth 100%, so in a
    /// narrower column it takes the column (comps/static_map.go, "Narrower
    /// than the request"). Lesson 4.11's demo column on a 402pt iPhone is
    /// 306pt, 48pt in from each side. Before grMobDimension's `relativeCap`
    /// the map's frame was a rigid 320 at x 47, 13pt past the column's
    /// right edge; the web and Compose already took the column.
    func testAWidthUnderAPercentageCapTakesTheColumn() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.11")!)
        XCTAssertTrue(text(app, beginningWith: "4.11").waitForExistence(timeout: 10), "lesson 4.11 did not open")

        let map = app.links["Map of Lisbon"]
        scroll(app, to: map)
        XCTAssertTrue(map.exists, "lesson 4.11 has no \"Map of Lisbon\" link")
        shot(app, "i_4.11_map")
        let window = app.windows.firstMatch.frame
        // The lesson column (32pt a side) and the demo panel's own 16pt.
        let column = (minX: window.minX + 48, maxX: window.maxX - 48)
        XCTAssertLessThan(column.maxX - column.minX, 320,
                          "the column is \(column.maxX - column.minX)pt, which does not bind the 320pt request; run this on a phone")
        XCTAssertLessThanOrEqual(map.frame.maxX, column.maxX + 1,
                                 "the map ends at x \(map.frame.maxX), past the column's \(column.maxX): MaxWidth(100%) did not cap its Width")
        XCTAssertEqual(map.frame.width, column.maxX - column.minX, accuracy: 2,
                       "the map is \(map.frame.width)pt wide in a \(column.maxX - column.minX)pt column")
        // The request is unchanged, and so is the height: CSS's max-width
        // narrows the box and leaves its Height alone.
        XCTAssertEqual(map.frame.height, 180, accuracy: 1, "the map's Height moved with its width")
    }

    /// Lesson 1.5's "short Scroll of twelve rows" states Height 160 with a
    /// 1pt border, so its viewport is 158pt. The web drew it as its 2px
    /// border until a host-page rule gave a nested Scroll its own height
    /// (session 2026-0924-1211); this holds the native half, which never had
    /// the web's zero basis but had never been measured either (N-080).
    func testANestedScrollKeepsItsStatedHeight() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/1.5")!)
        XCTAssertTrue(text(app, beginningWith: "1.5").waitForExistence(timeout: 10), "lesson 1.5 did not open")

        let first = app.staticTexts["Row 1"]
        scroll(app, to: first)
        XCTAssertTrue(first.exists, "the short Scroll's Row 1 never came on screen")
        shot(app, "i_1.5_short_scroll")
        let window = app.windows.firstMatch.frame
        let inner = app.scrollViews.allElementsBoundByIndex.filter {
            $0.frame.height < window.height / 2 && $0.frame.minY <= first.frame.minY && $0.frame.maxY >= first.frame.maxY
        }
        XCTAssertEqual(inner.count, 1, "expected one short scroll view round Row 1, found \(inner.count)")
        if let box = inner.first {
            XCTAssertEqual(box.frame.height, 158, accuracy: 1,
                           "the short Scroll's viewport is \(box.frame.height)pt, not its 160pt Height less a 1pt border a side")
        }
    }

    /// comps.Avatar pins FlexShrink(0), so a disc beside a text column that
    /// wraps keeps its stated size (4.3's list rows at 36, 1.1's profile
    /// card at the default 40). A browser shrank 4.3's to 34 before the pin;
    /// the pin is a prop both natives already honoured, so this is the check
    /// that nothing changed there (N-080). The disc is its initials' Text,
    /// labelled with the name, which is the first element named so.
    func testAnAvatarBesideWrappingTextKeepsItsSize() throws {
        let app = XCUIApplication()
        app.launch()
        for (lesson, name, size) in [("4.3", "June Gopher", CGFloat(36)), ("1.1", "Gopher McGrMob", CGFloat(40))] {
            app.open(URL(string: "grmob://lesson/\(lesson)")!)
            XCTAssertTrue(text(app, beginningWith: lesson).waitForExistence(timeout: 10), "lesson \(lesson) did not open")
            let disc = app.staticTexts.matching(NSPredicate(format: "label == %@", name)).firstMatch
            scroll(app, to: disc)
            XCTAssertTrue(disc.exists, "lesson \(lesson) has no element named \(name)")
            shot(app, "i_\(lesson)_avatar")
            XCTAssertEqual(disc.frame.width, size, accuracy: 0.5, "\(lesson)'s avatar is \(disc.frame.width)pt wide, not \(size)")
            XCTAssertEqual(disc.frame.height, size, accuracy: 0.5, "\(lesson)'s avatar is \(disc.frame.height)pt tall, not \(size)")
        }
    }
}
