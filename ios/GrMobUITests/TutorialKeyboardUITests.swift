import XCTest

/// The software keyboard, seen from both sides of the bridge:
///
///   Go ──▶ keyboard   core.Autocapitalize and core.Autocorrect reach UIKit's
///                     text input traits (lesson 2.3's keyboard-hint field)
///   keyboard ──▶ Go   the keyboard coming up and going away reaches
///                     core.Window.KeyboardUp (lesson 4.21's readout)
///
/// Neither shows in a type-check, and typeText cannot test the first: it
/// delivers characters as a hardware keyboard would, past the shift state and
/// the corrections. So the keys are tapped one at a time on the keyboard drawn
/// on screen, whose key labels are also how the shift state is read: "T" while
/// shifted, "t" while not.
///
/// That needs the software keyboard on screen. A simulator with Simulator.app
/// open connects the Mac's keyboard by default and keeps the software one off
/// it (I/O ▸ Keyboard ▸ Connect Hardware Keyboard), and the tests skip then
/// rather than fail: the setting is the person's, not the app's.
///
/// Requires the tutorial in the framework (`ios/build.sh ./examples/tutorial`).
final class TutorialKeyboardUITests: XCTestCase {

    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    // MARK: helpers

    private func open(lesson: String) -> XCUIApplication {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/\(lesson)")!)
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", lesson)).firstMatch
                        .waitForExistence(timeout: 15), "lesson \(lesson) did not open")
        return app
    }

    private func shot(_ name: String) {
        guard let dir = ProcessInfo.processInfo.environment["GRMOB_SHOTS_DIR"], !dir.isEmpty else { return }
        let png = XCUIScreen.main.screenshot().pngRepresentation
        try? png.write(to: URL(fileURLWithPath: dir).appendingPathComponent("\(name).png"))
    }

    /// Drags `target` into the upper half, clear of where the keyboard will be
    /// and aiming a third of the way down. By the distance measured off its frame (a lesson is a plain
    /// Scroll, so a view off screen still has one).
    ///
    /// By half that distance each time, because a drag this quick carries the
    /// page about twice as far as the finger went even with the hold at its
    /// end (iOS 26.5 simulator). Dragging the whole distance put the field as
    /// far off the other side, and back again, for as long as the loop ran.
    private func scroll(_ app: XCUIApplication, to target: XCUIElement) {
        let window = app.windows.firstMatch.frame
        for _ in 0..<12 {
            let y = target.frame.midY / window.height
            if y > 0.15 && y < 0.5 { return }
            let off = target.frame.midY - window.height * 0.33
            let dy = max(-window.height * 0.5, min(window.height * 0.5, off / 2))
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.03, dy: dy > 0 ? 0.85 : 0.3))
            from.press(forDuration: 0.02, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -dy)),
                       withVelocity: .fast, thenHoldForDuration: 0.2)
        }
    }

    /// The keyboard once it is on screen, past the first-run "slide to type"
    /// sheet. Throws XCTSkip when a hardware keyboard keeps it off the bottom.
    private func softwareKeyboard(_ app: XCUIApplication) throws -> XCUIElement {
        let keyboard = app.keyboards.firstMatch
        XCTAssertTrue(keyboard.waitForExistence(timeout: 5), "the field brought up no keyboard at all")
        let window = app.windows.firstMatch.frame
        if keyboard.frame.minY >= window.maxY - 1 || keyboard.frame.height < 150 {
            throw XCTSkip("a hardware keyboard is connected, so the software one is off screen")
        }
        let intro = app.buttons["Continue"]
        if intro.exists { intro.tap() }
        return keyboard
    }

    /// Taps each character's key, whichever case the keyboard shows it in.
    private func tapKeys(_ app: XCUIApplication, _ text: String) {
        for c in text {
            let names = c == " " ? ["space"] : [String(c), c.uppercased()]
            let key = names.map { app.keyboards.keys[$0] }.first { $0.exists }
            guard let key else { return XCTFail("the keyboard shows no key for \"\(c)\"") }
            key.tap()
        }
    }

    /// Two hyphens and a space, from the number plane. Smart dashes join them.
    private func tapDashes(_ app: XCUIApplication) {
        app.keyboards.keys["numbers"].firstMatch.tap()
        app.keyboards.keys["-"].tap()
        app.keyboards.keys["-"].tap()
        app.keyboards.keys["space"].tap()
        usleep(300_000)
    }

    // MARK: 2.3: the hints reach the keyboard

    /// The same few keys, typed literally and then with the platform's own
    /// help. The second half is what makes the first mean something: it shows
    /// the keyboard here does shift and does replace when nobody asks it not
    /// to, and that a field which drops the props gets that back the next
    /// time it takes focus.
    func testTheLiteralFieldIsLeftAlone() throws {
        let app = open(lesson: "2.3")
        let field = app.textFields.matching(NSPredicate(format: "label == 'Typed text'")).firstMatch
        scroll(app, to: field)
        XCTAssertTrue(field.exists, "2.3 has no keyboard-hint field")

        field.tap()
        _ = try softwareKeyboard(app)
        XCTAssertTrue(app.keyboards.keys["t"].waitForExistence(timeout: 3),
                      "CapitalizeNone: the keyboard came up shifted on an empty field")
        tapKeys(app, "teh ")
        tapDashes(app)
        shot("kb-2.3-literal")
        XCTAssertEqual(field.value as? String, "teh -- ", "a literal field was corrected")

        // Give the field up, drop both props, and take it again.
        app.keyboards.buttons.matching(NSPredicate(format: "label ==[c] 'return'")).firstMatch.tap()
        app.buttons.matching(NSPredicate(format: "label == 'Default'")).firstMatch.tap()
        app.switches.matching(NSPredicate(format: "label == 'Autocorrect'")).firstMatch.tap()
        usleep(500_000)
        field.tap()
        _ = try softwareKeyboard(app)
        app.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 7))
        XCTAssertTrue(app.keyboards.keys["T"].waitForExistence(timeout: 3),
                      "Default: iOS capitalizes sentences, and the keyboard is not shifted on an empty field")
        tapKeys(app, "teh ")
        tapDashes(app)
        shot("kb-2.3-default")
        // The dash and not the word: the simulator underlines "Teh" and offers
        // suggestions again, but does not replace it on space. Smart dashes go
        // on and off with the same prop (core.Autocorrect).
        let helped = (field.value as? String) ?? ""
        XCTAssertTrue(helped.hasPrefix("T") && helped.contains("—"),
                      "with the props gone the platform's own help did not come back: \(helped)")
    }

    /// Each kind by the shift it leaves: words shifts again after a space,
    /// All never lets go.
    func testEachCapitalizationReachesTheKeyboard() throws {
        let app = open(lesson: "2.3")
        let field = app.textFields.matching(NSPredicate(format: "label == 'Typed text'")).firstMatch
        for (kind, want) in [("Words", "Ab Ab "), ("All", "AB AB "), ("Sentences", "Ab ab ")] {
            let segment = app.buttons.matching(NSPredicate(format: "label == %@", kind)).firstMatch
            scroll(app, to: field)
            segment.tap()
            usleep(300_000)
            field.tap()
            _ = try softwareKeyboard(app)
            tapKeys(app, "ab ab ")
            shot("kb-2.3-\(kind)")
            XCTAssertEqual(field.value as? String, want, "\(kind): the keyboard's shift")
            app.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: want.count))
            app.keyboards.buttons.matching(NSPredicate(format: "label ==[c] 'return'")).firstMatch.tap()
        }
    }

    // MARK: 4.21: the keyboard reaches Go

    func testTheWindowRecordFollowsTheKeyboard() throws {
        let app = open(lesson: "4.21")
        let field = app.textFields.matching(NSPredicate(format: "label == 'Keyboard test'")).firstMatch
        scroll(app, to: field)
        let up = app.staticTexts.matching(NSPredicate(format: "label == 'up'")).firstMatch
        let down = app.staticTexts.matching(NSPredicate(format: "label == 'down'")).firstMatch
        XCTAssertTrue(down.waitForExistence(timeout: 5), "the readout does not start at down")

        field.tap()
        _ = try softwareKeyboard(app)
        XCTAssertTrue(up.waitForExistence(timeout: 5), "the keyboard is up and Go was not told")
        shot("kb-4.21-up")

        app.keyboards.buttons.matching(NSPredicate(format: "label ==[c] 'return'")).firstMatch.tap()
        XCTAssertTrue(down.waitForExistence(timeout: 5), "the keyboard went away and Go was not told")
        shot("kb-4.21-down")
    }
}
