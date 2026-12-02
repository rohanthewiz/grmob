import XCTest

/// The cart widgets (lesson 4.43, N-123) and BibleStudy (lesson 4.44, N-126)
/// on SwiftUI, driven the way a finger would.
///
///	4.43  SwipeToRemove on: a leftward swipe on a line removes it, and a
///	      vertical drag that starts on a line scrolls the page and removes
///	      nothing. CartLine carries core.OnSwipe, so this is N-168's case
///	      on a second widget: before GrMobSwipePan the drag held the page.
///	4.44  a verse row is a button named for its verse; a tap opens the
///	      study sheet titled for that verse, and a tool opens its page in
///	      Safari through core.OpenURL.
///
/// The cart is read from CartButton's spoken count ("Cart, 3 items"), which
/// is Go's own figure, so a swipe that also tapped a line's Stepper or
/// Remove would show as a wrong count.
///
/// Screenshots go to GRMOB_SHOT_DIR as in TutorialNativeFloorsUITests.
final class TutorialCartAndStudyUITests: XCTestCase {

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

    /// Drags the page up from its leading margin until `target` is
    /// hittable. The margin, because a drag that starts on a swipeable line
    /// is one of the things measured below.
    private func scroll(_ app: XCUIApplication, until target: XCUIElement, _ what: String) {
        var n = 0
        while !(target.exists && target.isHittable) && n < 25 {
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.03, dy: 0.75))
            from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: 0, dy: -150)),
                       withVelocity: .slow, thenHoldForDuration: 0.2)
            n += 1
        }
        XCTAssertTrue(target.isHittable, "\(what) never came on screen")
    }

    private func any(_ app: XCUIApplication, beginningWith prefix: String) -> XCUIElement {
        app.descendants(matching: .any).matching(NSPredicate(format: "label BEGINSWITH %@", prefix)).firstMatch
    }

    private func waitForLabel(_ element: XCUIElement, beginningWith prefix: String, _ why: String,
                              file: StaticString = #filePath, line: UInt = #line) {
        let deadline = Date().addingTimeInterval(3)
        while !element.label.hasPrefix(prefix) && Date() < deadline {
            RunLoop.current.run(until: Date().addingTimeInterval(0.1))
        }
        XCTAssertTrue(element.label.hasPrefix(prefix), "\(why) (read \"\(element.label)\")", file: file, line: line)
    }

    func testSwipeToRemoveTakesALineAndAVerticalDragOnALineScrolls() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.43")!)
        let count = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Cart,")).firstMatch
        XCTAssertTrue(count.waitForExistence(timeout: 10), "lesson 4.43 did not open")
        waitForLabel(count, beginningWith: "Cart, 3 items", "the lesson opens on a kettle and two filters")

        let toggle = app.switches["Swipe to remove a line"]
        scroll(app, until: toggle, "the Swipe to remove switch")
        toggle.tap()

        let filters = any(app, beginningWith: "Filters (100),")
        scroll(app, until: filters, "the filters line")
        shot(app, "i_4.43_lines")

        // Up from the middle of the line: the page moves, the cart does not.
        let before = filters.frame.minY
        let mid = filters.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5))
        mid.press(forDuration: 0.05, thenDragTo: mid.withOffset(CGVector(dx: 0, dy: -100)),
                  withVelocity: .slow, thenHoldForDuration: 0.2)
        RunLoop.current.run(until: Date().addingTimeInterval(1))
        let moved = before - filters.frame.minY
        XCTAssertGreaterThan(moved, 50, "a vertical drag on a swipeable line should scroll the page (moved \(moved)pt)")
        waitForLabel(count, beginningWith: "Cart, 3 items", "a vertical drag should remove nothing")

        // Leftward across the line: it goes, and only it.
        let from = filters.coordinate(withNormalizedOffset: CGVector(dx: 0.8, dy: 0.5))
        from.press(forDuration: 0.05, thenDragTo: from.withOffset(CGVector(dx: -220, dy: 0)),
                   withVelocity: .fast, thenHoldForDuration: 0)
        waitForLabel(count, beginningWith: "Cart, 1 item", "a leftward swipe should remove the filters line")
        XCTAssertFalse(any(app, beginningWith: "Filters (100),").exists, "the filters line is still drawn")
        XCTAssertTrue(any(app, beginningWith: "Pour-over kettle,").exists, "the kettle line went too")
        shot(app, "i_4.43_swiped")
    }

    func testAVerseOpensItsStudySheetAndAToolOpensSafari() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.44")!)
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "4.44"))
            .firstMatch.waitForExistence(timeout: 10), "lesson 4.44 did not open")

        let verse = app.buttons.matching(NSPredicate(format: "label BEGINSWITH %@", "Verse 2,")).firstMatch
        scroll(app, until: verse, "verse 2's row")
        shot(app, "i_4.44_rows")
        verse.tap()

        let title = any(app, beginningWith: "Psalms 23:2 (KJV)")
        XCTAssertTrue(title.waitForExistence(timeout: 3), "the sheet is not titled for verse 2")
        let tool = app.buttons["Cross-references"]
        XCTAssertTrue(tool.waitForExistence(timeout: 3), "the sheet has no Cross-references tool")
        shot(app, "i_4.44_sheet")

        tool.tap()
        let safari = XCUIApplication(bundleIdentifier: "com.apple.mobilesafari")
        XCTAssertTrue(safari.wait(for: .runningForeground, timeout: 10),
                      "core.OpenURL did not bring Safari forward")
        // Leave the simulator as found.
        safari.terminate()
    }
}
