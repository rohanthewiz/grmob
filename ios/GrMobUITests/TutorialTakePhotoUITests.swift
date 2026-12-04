import XCTest

/// core.TakePhoto on iOS: lesson 4.45's "Take a photo" button calls
/// core.TakePhoto, and the iOS host (App/PhotoCapture.swift) answers.
///
/// The Simulator has no camera — `UIImagePickerController
/// .isSourceTypeAvailable(.camera)` is false there — so the answer this test
/// can see is "unavailable", and that is what it pins: the whole round trip
/// (Go → "photo" system event → PhotoCapture → "photo" host event → Go →
/// re-render) with no camera UI in the way, and no permission prompt either,
/// since the host must refuse before it asks for access it could not use.
///
/// The taken path needs a device: a picture comes back as a file:// src in
/// Caches/grmob-photos, drawn by the same lesson.
///
/// Screenshots go to GRMOB_SHOT_DIR as in TutorialNativeFloorsUITests.
final class TutorialTakePhotoUITests: XCTestCase {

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

    func testTakePhotoOnTheSimulatorAnswersUnavailable() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.45")!)
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "4.45"))
            .firstMatch.waitForExistence(timeout: 10), "lesson 4.45 did not open")

        let take = app.buttons.matching(NSPredicate(format: "label == %@", "Take a photo")).firstMatch
        var swipes = 0
        while !(take.exists && take.isHittable) && swipes < 10 {
            app.swipeUp(velocity: .slow)
            swipes += 1
        }
        XCTAssertTrue(take.isHittable, "the Take a photo button never came on screen")
        take.tap()

        let answer = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "Unavailable:")).firstMatch
        let answered = answer.waitForExistence(timeout: 10)
        shot(app, "i_4.45_take_photo_unavailable")
        XCTAssertTrue(answered, "no 'Unavailable' answer after Take a photo on a device with no camera")
        // The buttons are enabled again: the request was answered, not left
        // waiting (a host that never replied would leave them disabled).
        XCTAssertTrue(take.isEnabled, "Take a photo stayed disabled: the request was never answered")
    }

    /// The live viewfinder (core.CameraView) on a device with no camera: the
    /// preview reports "unavailable" through OnError rather than prompting
    /// for access it could not use, and Shoot answers a capture with the
    /// same status through the photo channel.
    func testViewfinderOnTheSimulatorReportsUnavailable() throws {
        let app = XCUIApplication()
        app.launch()
        app.open(URL(string: "grmob://lesson/4.45")!)
        XCTAssertTrue(app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "4.45"))
            .firstMatch.waitForExistence(timeout: 10), "lesson 4.45 did not open")

        let toggle = app.switches.matching(NSPredicate(format: "label == %@", "Show the viewfinder")).firstMatch
        var swipes = 0
        while !(toggle.exists && toggle.isHittable) && swipes < 15 {
            app.swipeUp(velocity: .slow)
            swipes += 1
        }
        XCTAssertTrue(toggle.isHittable, "the viewfinder switch never came on screen")
        toggle.tap()
        // The status caption sits under the 280pt preview.
        app.swipeUp(velocity: .slow)

        let reported = app.staticTexts.matching(NSPredicate(format: "label == %@", "The camera reports: unavailable")).firstMatch
        let ok = reported.waitForExistence(timeout: 10)
        shot(app, "i_4.45_viewfinder_unavailable")
        XCTAssertTrue(ok, "the viewfinder did not report 'unavailable' on a device with no camera")

        let shoot = app.buttons.matching(NSPredicate(format: "label == %@", "Shoot")).firstMatch
        XCTAssertTrue(shoot.waitForExistence(timeout: 5), "no Shoot button under the viewfinder")
        shoot.tap()
        let answered = app.staticTexts.matching(NSPredicate(format: "label BEGINSWITH %@", "Capture unavailable"))
            .firstMatch.waitForExistence(timeout: 10)
        shot(app, "i_4.45_viewfinder_capture_unavailable")
        XCTAssertTrue(answered, "a capture from a preview with no camera was not answered 'unavailable'")
    }
}
