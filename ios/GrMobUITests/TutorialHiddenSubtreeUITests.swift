import XCTest

/// core.AccessibilityHidden on SwiftUI (N-171), through lesson 4.18's Drawer.
///
/// comps.Drawer hides whichever of its two layers is not in use: the panel
/// while shut, the screen behind it while open. Until N-171 neither was ever
/// hidden on iOS. Every node that was not hidden stated
/// `accessibilityHidden(false)`, SwiftUI settles the flag by the outermost
/// value stated, so the screen's root re-exposed every hidden subtree below
/// it (see GrMobHidden in GrMobStyle.swift). Here that showed as a shut
/// drawer's ✕ and destinations in the tree, at x = −254, off the screen.
///
/// # Why the Drawer and not the Gallery
///
/// XCUITest lists every view under a container that is an accessibility
/// element of its own (`accessibilityElement(children:)`, which a labelled
/// GrMob container becomes), hidden or not: in a plain SwiftUI app a Text
/// stating `accessibilityHidden(true)` inside a labelled `.contain` group is
/// still found, though VoiceOver never reaches it. comps.Gallery is such a
/// group ("Gallery"), so a flipped card's front picture is found here with or
/// without the fix. What VoiceOver reaches there was checked in a scratch app
/// that walks UIKit's accessibility containers (accessibilityElements,
/// isAccessibilityElement, accessibilityElementsHidden): before the fix a
/// flipped card read its back, then its front's title, description and
/// picture, then the card off the stage; after it, the back alone. The
/// Drawer's layers sit under no labelled container, so XCUITest can tell.
final class TutorialHiddenSubtreeUITests: XCTestCase {

    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    private func text(_ app: XCUIApplication, beginningWith prefix: String) -> XCUIElement {
        app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", prefix)).firstMatch
    }

    /// Polls for up to two seconds until `element.exists` is `want`: a layer
    /// is hidden or shown by the update that opens or shuts the drawer, and
    /// XCUITest may read the tree in between.
    private func settle(_ element: XCUIElement, exists want: Bool) -> Bool {
        let deadline = Date().addingTimeInterval(2)
        while element.exists != want && Date() < deadline {
            RunLoop.current.run(until: Date().addingTimeInterval(0.1))
        }
        return element.exists == want
    }

    func testTheDrawerLayerNotInUseIsOutOfTheTree() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.18")!)
        XCTAssertTrue(text(app, beginningWith: "4.18").waitForExistence(timeout: 10), "lesson 4.18 did not open")

        let menu = app.buttons["Open navigation"]
        var swipes = 0
        while !(menu.exists && menu.isHittable) && swipes < 20 {
            app.swipeUp(velocity: .slow)
            swipes += 1
        }
        XCTAssertTrue(menu.isHittable, "the drawer's ☰ never came on screen")

        // Shut: the screen is read, the panel is not.
        let close = app.buttons["Close Notebook"]
        let starred = app.buttons["Starred"]
        let showing = text(app, beginningWith: "Showing ")
        XCTAssertTrue(showing.exists, "the screen layer should be in the tree while the drawer is shut")
        XCTAssertFalse(close.exists, "a shut drawer's ✕ is in the accessibility tree")
        XCTAssertFalse(starred.exists, "a shut drawer's destinations are in the accessibility tree")

        // Open: the panel is read, the screen behind it is not.
        menu.tap()
        XCTAssertTrue(close.waitForExistence(timeout: 5), "the drawer did not open")
        XCTAssertTrue(starred.exists, "an open drawer's destinations should be in the tree")
        XCTAssertTrue(settle(showing, exists: false), "the screen behind an open drawer is in the accessibility tree")
        XCTAssertFalse(menu.exists, "the ☰ behind an open drawer is in the accessibility tree")

        // Shut again, by the ✕: the two swap back.
        close.tap()
        XCTAssertTrue(menu.waitForExistence(timeout: 5), "the ☰ did not come back when the drawer shut")
        XCTAssertTrue(settle(close, exists: false), "the ✕ stayed in the tree after the drawer shut")
        XCTAssertTrue(showing.exists, "the screen did not come back into the tree when the drawer shut")
    }
}
