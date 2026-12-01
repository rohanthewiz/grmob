import SwiftUI

/// core.Style.Inert on iOS: the keyboard's half.
///
/// # What is left for a phone to do
///
/// Inert is the web's `inert`: out of the accessibility tree, out of pointer
/// events, out of the keyboard's reach. On the phones the first two halves
/// belong to other flags. AccessibilityHidden keeps VoiceOver out, and
/// whatever covers the layer (a Drawer's scrim) keeps touch out. The keyboard's
/// focus traversal is what is left, and Compose already takes that half
/// (LocalGrMobInert in Renderer.kt).
///
/// # What a hardware keyboard reaches on iPadOS
///
/// Measured on the iOS 26.5 iPad simulator, with a scratch app driven by
/// XCUITest's typeKey (Tab and Shift-Tab, the simulator's hardware keyboard
/// path). Full Keyboard Access was off, as it is by default.
///
///	                                       Tab / Shift-Tab   a tap
///	UITextField, UITextView                reached           takes it
///	  … under .accessibilityHidden(true)   reached           takes it
///	SwiftUI Button, no modifier            never reached     —
///	SwiftUI Button with .focusable(true)   reached           —
///
/// So without Full Keyboard Access the gap was the text controls, and
/// AccessibilityHidden does not close it. A shut comps.Drawer whose Body held
/// a search field gave that field to Tab. An open one gave Tab every field of
/// the screen behind it.
///
/// # How the gate works
///
/// RenderNode opens `\.grMobInert` at an Inert node (GrMobInertScope), and the
/// four UIKit text controls read it in updateUIView: the line field, the text
/// area, the code editor's buffer and the rich-text document. Each of them is
/// a GrMobGatedTextField or a GrMobGatedTextView, which refuses two things
/// while inert:
///
///   - canBecomeFocused, the focus system's question. On its own it leaked.
///     The first Tab from the field above the region skipped it, but in later
///     trials Shift-Tab landed in it and a tap took it. UIKit has a text-field
///     traversal outside the focus system, and that one asks only for the
///     responder.
///   - canBecomeFirstResponder, the responder's question. With both refused,
///     no Tab, Shift-Tab or tap reached the region's fields, in any trial.
///
/// Refusing the responder also refuses a core.Focus aimed inside: the
/// command's becomeFirstResponder returns false. Compose refuses it too,
/// because requestFocus asks the same focus target whether it can focus. A
/// field that already holds the responder when its subtree turns inert
/// resigns it, as the browser blurs focus inside a subtree that turns inert.
///
/// # Why not a SwiftUI modifier on the Inert node
///
///   - `.focusable(false)` on the container gated the fields under it on the
///     first Tab, and later in the same walk leaked as the focus-only gate
///     did. Its other state, `.focusable(true)`, is not neutral. On a
///     container, Tab left the field above it and no field took the responder
///     again. On a Button, it added a Tab stop the plain Button does not
///     have. With no neutral state, flipping
///     it needs an `if`, and the branch would re-identify the subtree whenever
///     Inert flips. comps.Drawer flips it on every open and close. That
///     restarts the panel's slide, and it gives the screen behind fresh text
///     fields (the N-106 lesson, on Compose).
///   - `.disabled(true)` makes a different claim. It dims system controls and
///     greys a text field, and VoiceOver says "dimmed". See core.Style.Inert's
///     table.
///
/// An environment value has neither problem. Its modifier is the same view
/// type whatever the value, so the subtree keeps its identity, and only the
/// views that read it change.
///
/// # What is not gated
///
/// SwiftUI's own controls: Button, Toggle, Slider and the select Menu. Without
/// Full Keyboard Access, Tab never reached a plain Button, so there is nothing
/// to gate. With it turned on through its preference (simctl defaults), Tab
/// moved no text field and @FocusState reported no Button, so the probe could
/// not see where focus went. Full Keyboard Access is an
/// assistive technology working from the accessibility tree, so it is
/// expected to honour AccessibilityHidden, which Drawer sets beside Inert.
/// That expectation is unverified, and a real iPad with the setting on is the
/// check.
private struct GrMobInertKey: EnvironmentKey {
    static let defaultValue = false
}

extension EnvironmentValues {
    /// True at and below a core.Inert node; see GrMobInert.swift.
    var grMobInert: Bool {
        get { self[GrMobInertKey.self] }
        set { self[GrMobInertKey.self] = newValue }
    }
}

/// Opens `\.grMobInert` at an Inert node, for the node and its subtree.
///
/// One-way, like `.disabled` and Compose's LocalGrMobInert: an Inert(false)
/// below an inert ancestor does not reopen the subtree, because the transform
/// only ever sets true. That matches the web too, where an ancestor's `inert`
/// covers every descendant whatever they say.
///
/// Applied to every node, without a condition. The transform is the same
/// modifier type whatever `inert` is, so a node whose Inert flips keeps its
/// identity and its subtree's state. See RenderNode.
struct GrMobInertScope: ViewModifier {
    let inert: Bool

    func body(content: Content) -> some View {
        content.transformEnvironment(\.grMobInert) { above in
            if inert { above = true }
        }
    }
}

#if canImport(UIKit)

import UIKit

/// The line field's UITextField, gated by core.Inert; see GrMobInert.swift.
///
/// The UITextField and UITextView classes need the same two overrides. They
/// cannot share them through a protocol extension, because an override has to
/// be declared in the class, so each class declares its own pair and both
/// share grMobResignWhenInert.
class GrMobGatedTextField: UITextField {
    /// Set from `\.grMobInert` in updateUIView, before the focus command runs,
    /// so a command that arrives in the pass that clears Inert finds the field
    /// open (GrMobEditorFocus applies the command one runloop turn later in
    /// any case).
    var inert = false {
        didSet { if inert && !oldValue { grMobResignWhenInert(self) { $0.inert } } }
    }

    override var canBecomeFocused: Bool { !inert && super.canBecomeFocused }
    override var canBecomeFirstResponder: Bool { !inert && super.canBecomeFirstResponder }
}

/// The UITextView every text area, code buffer and rich-text document is
/// built on, gated by core.Inert; see GrMobInert.swift and
/// GrMobGatedTextField.
///
/// It declares no initialiser, so it inherits all of UITextView's.
/// GrMobUnwrappedTextView depends on that, because its code buffer is built
/// with `init(usingTextLayoutManager:)`. That is a convenience initialiser,
/// and a subclass keeps it only while it inherits every designated one.
class GrMobGatedTextView: UITextView {
    /// See GrMobGatedTextField.inert.
    var inert = false {
        didSet { if inert && !oldValue { grMobResignWhenInert(self) { $0.inert } } }
    }

    override var canBecomeFocused: Bool { !inert && super.canBecomeFocused }
    override var canBecomeFirstResponder: Bool { !inert && super.canBecomeFirstResponder }
}

/// Hands back the responder when a field holding it turns inert, as the
/// browser blurs focus inside a subtree that turns inert. Refusing
/// canBecomeFirstResponder from then on does not take the responder away from
/// the field that already has it.
///
/// One runloop turn later, not in place. The flag is set inside updateUIView,
/// which is inside SwiftUI's update, and resigning runs the coordinator's
/// end-of-editing path, which dispatches core.OnBlur to Go. The flag is read
/// again after the hop, so a subtree that turned inert and back within one
/// turn keeps its caret.
private func grMobResignWhenInert<V: UIView>(_ view: V, stillInert: @escaping (V) -> Bool) {
    DispatchQueue.main.async { [weak view] in
        guard let view, stillInert(view), view.isFirstResponder else { return }
        view.resignFirstResponder()
    }
}

#endif
