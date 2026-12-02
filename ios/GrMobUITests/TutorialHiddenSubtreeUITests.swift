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

    /// A hidden sibling is in a shown element's frame: a known defect,
    /// N-174, pinned with XCTExpectFailure.
    ///
    /// comps.Gallery's stage is a ZStack holding the current card and the
    /// cards off the stage, which are hidden. SwiftUI folds a view that is
    /// not an accessibility element, and states any accessibility modifier,
    /// into its one visible element, and that element's frame (where
    /// VoiceOver draws its ring) becomes the union of the whole view, hidden
    /// content included. Every GrMob container states two such modifiers
    /// (GrMobHidden's `isEnabled: false` and grMobRole's empty traits), so
    /// the current card's frame takes in the off-stage cards: 734pt against
    /// its own 426pt picture here. The Next list's N-174 has the plain-SwiftUI
    /// measurements and ai_docs/plans/n174-quiet-containers.patch the
    /// candidate fix. When a fix lands this test reports "Expected failure
    /// … but none recorded": delete the XCTExpectFailure then.
    ///
    /// The yardstick is the card's own picture, not the stage: a filled
    /// picture's frame is its scaled bitmap (426pt at x = −12 on a 402pt
    /// iPhone), wider than the stage that clips it, and the card's frame is
    /// the union of its content. A card holding the off-stage cards reaches
    /// far past the picture's trailing edge, where they wait.
    func testTheCurrentCardsFrameTakesInTheHiddenCards() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.41")!)
        XCTAssertTrue(text(app, beginningWith: "4.41").waitForExistence(timeout: 10), "lesson 4.41 did not open")

        let card = app.descendants(matching: .any)
            .matching(NSPredicate(format: "label BEGINSWITH %@", "1 of 5, ")).firstMatch
        let picture = app.images["A river winding through a green valley under cliffs"]
        let next = app.buttons["Next"]
        var swipes = 0
        while !(next.exists && next.isHittable) && swipes < 25 {
            app.swipeUp(velocity: .slow)
            swipes += 1
        }
        XCTAssertTrue(card.exists, "the first card is not in the tree")
        XCTAssertTrue(picture.exists, "the first card's picture is not in the tree")

        let frame = card.frame, own = picture.frame
        XCTExpectFailure("N-174: SwiftUI folds the stage into its one visible card, hidden cards' frames and all") {
            XCTAssertLessThanOrEqual(frame.maxX, own.maxX + 1,
                                     "the current card's frame (\(frame)) reaches past its picture (\(own)): "
                                     + "the hidden cards beside it are folded into it")
        }
        XCTAssertGreaterThanOrEqual(frame.minX, own.minX - 1,
                                    "the current card's frame (\(frame)) starts before its picture (\(own))")
    }
}
