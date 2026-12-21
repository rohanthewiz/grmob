#if canImport(UIKit)

import SwiftUI
import UIKit

/// core.Input, InputPassword, NumericInput and TextArea: a UITextField, or a
/// UITextView for the multiline one, hosted in SwiftUI.
///
/// # The controlled-input compromise
///
/// Go owns the value, but the keyboard needs its keystrokes shown at once, and
/// the Go round trip is asynchronous. So the field is the user's *while
/// focused* (every edit is sent upstream, and a late echo never snaps the caret
/// back) and Go's when not (an upstream change such as a validation rewrite or
/// a restored state lands the moment the user is not typing).
///
/// The one upstream change that must land mid-focus is a deliberate rewrite:
/// Go clearing the draft after a submit, or a transform normalising each key.
/// Echoes and rewrites are told apart by bookkeeping, not heuristics: every
/// edit goes to Go with a sequence number and the rewrite epoch this field has
/// adopted, and Go stamps the node with the last edit it applied and its own
/// rewrite count. A higher epoch is a rewrite and wins even while focused, and
/// the keys typed since the edit Go read are replayed onto it. See
/// TextEditLedger (GrMobTextEdits.swift) for the rule and core/text_edit.go
/// for the protocol.
///
/// # Why UIKit and not SwiftUI's TextField
///
/// This was a SwiftUI TextField over a `Binding<String>`, and the binding is a
/// second copy of the text. SwiftUI reconciles it with the UITextField it draws
/// on its own schedule, and a key that reaches UIKit between a rewrite being
/// assigned to the binding and SwiftUI pushing it down is overwritten without
/// the binding ever hearing of it. The ledger cannot replay a key it never saw.
///
/// Measured on the iOS 26.5 simulator, lesson 2.3 with UPPERCASE on, one
/// XCUITest `typeText("abcdefghijklmnopqrst")`, logging the binding's setter
/// and the stamps:
///
///	  stamp ABCDEFG (a rewrite)   local "ABCDEFg" → text = "ABCDEFG"
///	  set   ABCDEFGl                        ← h, i, j, k never reported
///	  ...
///	  final "ABCDEFGLMNOPQRST"
///
/// and "hello world" typed the same way came out "HELLO WOD". Every key under
/// a transform is answered by a rewrite, so the window is open on every key.
///
/// It is the iOS form of what Android's value-and-callback BasicTextField did
/// (Renderer.kt keeps the table), and the fix is the same one: one buffer.
/// Here that buffer is the UITextField's own text. A rewrite reads it and
/// writes it in one turn of the main thread, which is also the thread UIKit
/// delivers keys on. The keyboard can still deliver queued keys *inside* the
/// write, and GrMobTextInputCoordinator.write says how those are kept.
struct GrMobTextField: View {
    let node: GrMobNode
    let grow: GrMobGrow
    var password = false
    var numeric = false
    var multiline = false

    @Environment(\.grMobRuntime) private var runtime

    var body: some View {
        Group {
            if multiline {
                GrMobTextAreaRepresentable(node: node, runtime: runtime)
            } else {
                GrMobLineFieldRepresentable(node: node, runtime: runtime,
                                            password: password, numeric: numeric)
            }
        }
        .grMobBox(Self.boxStyle(node.style), grow: grow)
    }

    /// The style grMobBox is given: the node's, without its accessible name
    /// and hint, which go on the UIKit field itself (see applyAccessibility).
    ///
    /// grMobBox states a label with `.accessibilityElement(children:)` and
    /// `.accessibilityLabel`, which on a SwiftUI control names the control.
    /// On a hosted UIKit view it makes a new SwiftUI element around it:
    /// XCUITest on the iOS 26.5 simulator read lesson 5.7's field as an
    /// "Other" named "One-time code, 0 of 6 entered" holding an unnamed
    /// TextField. VoiceOver would meet a name with no field in it, then a
    /// field with no name. On the field, the name is the text field's own.
    static func boxStyle(_ s: GrMobStyle?) -> GrMobStyle? {
        guard var t = s else { return nil }
        t.accessibilityLabel = ""
        t.accessibilityHint = ""
        return t
    }
}

/// The node's accessible name and hint, on the UIKit view that is the control
/// (GrMobTextField.boxStyle says why not through grMobBox). nil rather than ""
/// for an unstated one, so UIKit's own reading (the placeholder, for a field
/// with no name) is left alone.
func applyAccessibility(_ view: UIView, _ s: GrMobStyle?) {
    let label = s?.accessibilityLabel ?? ""
    let hint = s?.accessibilityHint ?? ""
    view.accessibilityLabel = label.isEmpty ? nil : label
    view.accessibilityHint = hint.isEmpty ? nil : hint
}

// MARK: - The two representables

/// One line: a UITextField.
private struct GrMobLineFieldRepresentable: UIViewRepresentable {
    let node: GrMobNode
    let runtime: GrMobRuntime?
    let password: Bool
    let numeric: Bool

    func makeCoordinator() -> GrMobTextInputCoordinator { GrMobTextInputCoordinator() }

    func makeUIView(context: Context) -> GrMobGatedTextField {
        let field = GrMobGatedTextField()
        field.borderStyle = .none
        field.delegate = context.coordinator
        field.addTarget(context.coordinator, action: #selector(GrMobTextInputCoordinator.editingChanged),
                        for: .editingChanged)
        // A field is as wide as it is laid out, not as wide as its text:
        // SwiftUI proposes the width and sizeThatFits accepts it.
        field.setContentHuggingPriority(.defaultLow, for: .horizontal)
        field.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
        context.coordinator.input = field
        return field
    }

    /// The size SwiftUI's TextField gave: the width on offer, or, asked for an
    /// ideal size (a flex Row measuring its children's bases), the width of the
    /// text or the placeholder, whichever is wider. The height is one line of
    /// the field's font.
    func sizeThatFits(_ proposal: ProposedViewSize, uiView: GrMobGatedTextField, context: Context) -> CGSize? {
        let intrinsic = uiView.intrinsicContentSize
        let placeholder = (uiView.attributedPlaceholder?.size().width).map { ceil($0) } ?? 0
        let ideal = max(intrinsic.width, placeholder)
        let width = proposal.width.flatMap { $0.isFinite ? $0 : nil } ?? ideal
        return CGSize(width: width, height: ceil(uiView.font?.lineHeight ?? intrinsic.height))
    }

    /// The coordinator's settings first, because the value and the focus
    /// command below call back into it; the value before the focus command,
    /// so the responder arrives at text this pass has already settled.
    func updateUIView(_ field: GrMobGatedTextField, context: Context) {
        let coordinator = context.coordinator
        coordinator.configure(node: node, runtime: runtime)

        let look = GrMobTextLook(node.style)
        field.font = look.font
        field.textColor = look.color
        field.textAlignment = look.alignment(in: field)
        field.attributedPlaceholder = NSAttributedString(
            string: node.stringProp("placeholder"),
            attributes: [.font: look.font, .foregroundColor: UIColor.placeholderText])

        field.isSecureTextEntry = password
        field.keyboardType = numeric ? .decimalPad : grMobKeyboardType(node.stringProp("keyboard"))
        // A code the system can fill from a text message or a password
        // manager: iOS offers the SMS code above the keyboard for a field
        // that says it holds one. A digits keyboard on a text field is what
        // comps.PINInput asks for, and it is the one-time code's field.
        field.textContentType = node.stringProp("keyboard") == "digits" && !password ? .oneTimeCode : nil
        // core.Autocapitalize and core.Autocorrect. NumericInput ignores
        // both, as it ignores core.Keyboard: its pad has its own traits.
        field.applyGrMobTextTraits(autocapitalize: numeric ? "" : node.stringProp("autocapitalize"),
                                   autocorrect: numeric ? "" : node.stringProp("autocorrect"))
        field.returnKeyType = coordinator.returnKey
        // `.disabled(true)` in grMobBox reaches a representable as the
        // environment's isEnabled, and a UITextField has to be told.
        field.isEnabled = context.environment.isEnabled
        // core.Inert above: out of Tab's reach and refusing the responder,
        // set before the focus command below; see GrMobInert.swift.
        field.inert = context.environment.grMobInert
        applyAccessibility(field, node.style)

        coordinator.applyValue(node.stringProp("value"), editSeq: node.intProp("editSeq"),
                               editEpoch: node.intProp("editEpoch"),
                               stamped: node.props["editEpoch"] != nil)
        coordinator.applyFocus(epoch: node.intProp("focusEpoch"), action: node.stringProp("focusAction"))
    }
}

/// Several lines: a UITextView, `rows` lines tall, scrolling inside beyond.
///
/// `rows` lines reserved and no more, which is what the SwiftUI field it
/// replaced drew with `.lineLimit(rows, reservesSpace: true)`; 3 when the node
/// says nothing, as before.
private struct GrMobTextAreaRepresentable: UIViewRepresentable {
    let node: GrMobNode
    let runtime: GrMobRuntime?

    func makeCoordinator() -> GrMobTextInputCoordinator { GrMobTextInputCoordinator() }

    func makeUIView(context: Context) -> GrMobTextAreaView {
        let view = GrMobTextAreaView()
        view.delegate = context.coordinator
        context.coordinator.input = view
        return view
    }

    func sizeThatFits(_ proposal: ProposedViewSize, uiView: GrMobTextAreaView,
                      context: Context) -> CGSize? {
        let rows = node.intProp("rows") > 0 ? node.intProp("rows") : 3
        let line = uiView.font?.lineHeight ?? 20
        let spacing = GrMobTextLook(node.style).lineSpacing
        let height = ceil(CGFloat(rows) * line + CGFloat(rows - 1) * spacing)
        let width = proposal.width.flatMap { $0.isFinite ? $0 : nil }
            ?? ceil(max(uiView.placeholder.intrinsicContentSize.width, 80))
        return CGSize(width: width, height: height)
    }

    func updateUIView(_ view: GrMobTextAreaView, context: Context) {
        let coordinator = context.coordinator
        coordinator.configure(node: node, runtime: runtime)

        let look = GrMobTextLook(node.style)
        view.apply(look: look)
        view.placeholder.text = node.stringProp("placeholder")
        view.keyboardType = grMobKeyboardType(node.stringProp("keyboard"))
        // core.Autocapitalize and core.Autocorrect, as on the line field.
        view.applyGrMobTextTraits(autocapitalize: node.stringProp("autocapitalize"),
                                  autocorrect: node.stringProp("autocorrect"))
        // A disabled text view neither edits nor selects; a read-only one
        // would still select, which is not what core.Style.Disabled means.
        view.isEditable = context.environment.isEnabled
        view.isSelectable = context.environment.isEnabled
        // core.Inert, as on the line field; see GrMobInert.swift.
        view.inert = context.environment.grMobInert
        applyAccessibility(view, node.style)

        coordinator.applyValue(node.stringProp("value"), editSeq: node.intProp("editSeq"),
                               editEpoch: node.intProp("editEpoch"),
                               stamped: node.props["editEpoch"] != nil)
        coordinator.applyFocus(epoch: node.intProp("focusEpoch"), action: node.stringProp("focusAction"))
    }
}

/// The TextArea's view: a UITextView with the insets SwiftUI's plain field
/// had (none), and a placeholder, which UITextView does not draw.
final class GrMobTextAreaView: GrMobGatedTextView {
    let placeholder = UILabel()
    /// The attributes every run of text is drawn with. A UITextView keeps
    /// them on the text itself, so text assigned from Go gets them here and
    /// typed text gets them through typingAttributes.
    private(set) var attributes: [NSAttributedString.Key: Any] = [:]

    init() {
        super.init(frame: .zero, textContainer: nil)
        backgroundColor = .clear
        textContainerInset = .zero
        textContainer.lineFragmentPadding = 0
        isScrollEnabled = true
        placeholder.textColor = .placeholderText
        placeholder.numberOfLines = 0
        addSubview(placeholder)
    }

    required init?(coder: NSCoder) { fatalError("init(coder:) is not used") }

    func apply(look: GrMobTextLook) {
        let paragraph = NSMutableParagraphStyle()
        paragraph.lineSpacing = look.lineSpacing
        paragraph.alignment = look.alignment(in: self)
        let next: [NSAttributedString.Key: Any] = [
            .font: look.font, .foregroundColor: look.color, .paragraphStyle: paragraph,
        ]
        font = look.font
        placeholder.font = look.font
        placeholder.textAlignment = paragraph.alignment
        guard !NSDictionary(dictionary: next).isEqual(to: attributes) else { return }
        attributes = next
        typingAttributes = next
        // Restyle what is already there, keeping the selection.
        let selection = selectedRange
        attributedText = NSAttributedString(string: text ?? "", attributes: next)
        selectedRange = selection
    }

    /// Text from Go, in the field's attributes. Assigning `text` alone would
    /// draw it in the view's defaults until the next keystroke.
    func setText(_ value: String) {
        attributedText = NSAttributedString(string: value, attributes: attributes)
        refreshPlaceholder()
    }

    func refreshPlaceholder() {
        placeholder.isHidden = !(text ?? "").isEmpty
    }

    override func layoutSubviews() {
        super.layoutSubviews()
        let width = bounds.width
        let size = placeholder.sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude))
        placeholder.frame = CGRect(x: 0, y: 0, width: width, height: size.height)
    }
}

/// core.Keyboard's kinds as UIKit keyboards. numberPad is digits only and has
/// no return key, which is right for a code and for nothing that submits on
/// return; a caller asking for digits on a submitting field gets the pad
/// anyway, as it asked.
func grMobKeyboardType(_ kind: String) -> UIKeyboardType {
    switch kind {
    case "digits": return .numberPad
    case "decimal": return .decimalPad
    case "phone": return .phonePad
    case "email": return .emailAddress
    case "url": return .URL
    default: return .default
    }
}

/// core.Autocapitalize's kinds as UIKit's. An absent prop is .sentences,
/// UIKit's own default for both controls, so a field that stops asking gets
/// back what it had before it asked.
func grMobAutocapitalization(_ kind: String) -> UITextAutocapitalizationType {
    switch kind {
    case "none": return .none
    case "words": return .words
    case "characters": return .allCharacters
    default: return .sentences
    }
}

/// The text input traits core.Autocapitalize and core.Autocorrect set, as one
/// protocol both UIKit text controls already satisfy, so the line field and
/// the text area apply them through one function instead of two copies.
///
/// UITextInputTraits itself is not the parameter type: its members are
/// optional requirements of an @objc protocol, awkward to assign through.
/// UIKit imports them onto UITextField and UITextView as plain properties,
/// which is what these requirements match.
protocol GrMobTextTraitsTarget: AnyObject {
    var autocapitalizationType: UITextAutocapitalizationType { get set }
    var autocorrectionType: UITextAutocorrectionType { get set }
    var spellCheckingType: UITextSpellCheckingType { get set }
    var smartQuotesType: UITextSmartQuotesType { get set }
    var smartDashesType: UITextSmartDashesType { get set }
}

extension UITextField: GrMobTextTraitsTarget {}
extension UITextView: GrMobTextTraitsTarget {}

extension GrMobTextTraitsTarget {
    /// Every trait is assigned on every pass, defaults included: an update
    /// carries the whole props map, so a prop that stops being written must
    /// put the default back rather than leave the last value standing.
    ///
    /// "autocorrect": "off" turns off all four of UIKit's rewrites and flags
    /// at once (see core.Autocorrect for why they go together). .default is
    /// UIKit's own value for each, which defers to the person's Settings.
    ///
    /// UIKit reads traits when a control becomes first responder, so a change
    /// to a field that already has the keyboard shows on its next focus. That
    /// is the same as keyboardType beside it, and a field's traits are set
    /// when it is built, not while someone types.
    func applyGrMobTextTraits(autocapitalize: String, autocorrect: String) {
        autocapitalizationType = grMobAutocapitalization(autocapitalize)
        let literal = autocorrect == "off"
        autocorrectionType = literal ? .no : .default
        spellCheckingType = literal ? .no : .default
        smartQuotesType = literal ? .no : .default
        smartDashesType = literal ? .no : .default
    }
}

// MARK: - The look

/// The text style a field draws in, from the node's GrMobStyle: what
/// grMobTextStyle gives a SwiftUI Text, spelled for UIKit, which reads none of
/// SwiftUI's environment.
struct GrMobTextLook {
    let font: UIFont
    let color: UIColor
    /// SwiftUI has line spacing, not line height, and so does UIKit: the
    /// difference between the requested height and the font size, as
    /// grMobTextStyle approximates it.
    let lineSpacing: CGFloat
    private let align: String

    init(_ s: GrMobStyle?) {
        let size = (s?.fontSize ?? 0) > 0 ? s!.fontSize : 17
        // The same weight ladder the drawn Text and the min-content floor use,
        // in its CoreText half; UIFont.Weight's raw values are that scale.
        let weight = UIFont.Weight(rawValue: grMobFontWeightPair(s?.fontWeight ?? 0).1)
        font = UIFont.systemFont(ofSize: size, weight: weight)
        color = s?.textColor.map { UIColor($0) } ?? .label
        lineSpacing = (s?.lineHeight ?? 0) > 0 ? max(CGFloat(s!.lineHeight) - size, 0) : 0
        align = s?.align ?? ""
    }

    /// core.TextAlignments as NSTextAlignment. "end" follows the view's own
    /// layout direction, as SwiftUI's `.trailing` did; "justify" is drawn
    /// leading, as grMobTextAlignment draws it.
    func alignment(in view: UIView) -> NSTextAlignment {
        switch align {
        case "center": return .center
        case "end": return view.effectiveUserInterfaceLayoutDirection == .rightToLeft ? .left : .right
        default: return .natural
        }
    }
}

// MARK: - The coordinator: one field's half of the text-edit protocol

/// Everything about one field that is a decision rather than a view, shared
/// by both representables: the ledger, the focus edges, submit, and focus
/// commands.
final class GrMobTextInputCoordinator: NSObject, UITextFieldDelegate, UITextViewDelegate {
    /// The UITextField or UITextView this coordinator drives. UITextInput is
    /// the protocol both share for the caret and the composition.
    weak var input: (UIView & UITextInput)?

    private var runtime: GrMobRuntime?
    private var onChange = ""
    private var onSubmit = ""
    private var onFocus = ""
    private var onBlur = ""
    private var imeAction = ""

    /// What this field has sent Go and not yet heard back about.
    private var ledger = TextEditLedger()
    /// The (value, editSeq, editEpoch) last read. updateUIView runs for every
    /// reason SwiftUI has, and only a change to one of the three is news: an
    /// echo moves only the ack, and a refused edit moves the ack and the epoch
    /// and leaves the value where it was.
    private var lastStamp: (value: String, seq: Int, epoch: Int)?
    /// Go's value and epoch as of the last pass, which is what a field
    /// taking focus starts from.
    private var upstream = ""
    private var upstreamEpoch = 0
    /// The focus-command memory; see GrMobEditorFocus.swift.
    private var focus = GrMobEditorFocus()
    /// Up while `write` puts Go's text into the field.
    private var applying = false

    func configure(node: GrMobNode, runtime: GrMobRuntime?) {
        self.runtime = runtime
        onChange = node.stringProp("onChange")
        onSubmit = node.stringProp("onSubmit")
        onFocus = node.stringProp("onFocus")
        onBlur = node.stringProp("onBlur")
        // Decided in Go from core.UseFocusOrder: "next" on every field of a
        // declared order but the last. Go also wired onSubmit to advance the
        // focus, so this only chooses the key's label.
        imeAction = node.stringProp("imeAction")
    }

    /// The keyboard's action key: "next" for a field with somewhere to go
    /// (core.UseFocusOrder), "done" for one that acts on return, the plain
    /// return key for a field that does neither. Next is tested first because
    /// it is the more specific claim: Go only stamps it on a field whose
    /// onSubmit it wired itself.
    var returnKey: UIReturnKeyType {
        imeAction == "next" ? .next : (onSubmit.isEmpty ? .default : .done)
    }

    // MARK: The text, whichever view holds it

    private var text: String {
        (input as? UITextField)?.text ?? (input as? UITextView)?.text ?? ""
    }

    /// Assigning text sends no editingChanged and no textViewDidChange, so Go's
    /// own value is never reported back to it as typing.
    private func setText(_ value: String) {
        if let field = input as? UITextField {
            field.text = value
        } else if let area = input as? GrMobTextAreaView {
            area.setText(value)
        }
    }

    // MARK: Go -> the field

    func applyValue(_ value: String, editSeq: Int, editEpoch: Int, stamped: Bool) {
        upstream = value
        upstreamEpoch = editEpoch
        // Nothing lands mid-composition (a CJK input method's marked text).
        // The stamp is recorded only past this guard, so the pass after the
        // composition commits reads it.
        guard let input, input.markedTextRange == nil else { return }
        if let last = lastStamp, last == (value, editSeq, editEpoch) { return }
        lastStamp = (value, editSeq, editEpoch)

        guard input.isFirstResponder else {
            // Go's while blurred; anything in flight died with the focus.
            ledger.reset(value, epoch: editEpoch)
            if text != value { setText(value) }
            return
        }
        // Read and written in this one call, on the main thread, which is
        // where UIKit delivers keys: every key typed so far is in `local`,
        // and none is lost in a second copy of the text, which is the reason
        // this field is UIKit (see GrMobTextField). Keys the keyboard delivers
        // *during* the write are the one arrival left, and `write` and the
        // send after it are arranged for them.
        let local = text
        guard let next = ledger.upstream(value, ack: editSeq, goEpoch: editEpoch, local: local,
                                         stamped: stamped) else {
            return
        }
        // A rewrite, which wins even mid-typing: written as the smallest
        // replacement that turns the field's text into `next`, so UIKit moves
        // the caret as it does for any edit (see `write`).
        write(next)
        // What the field holds now is Go's text, plus any typing replayed onto
        // it, plus any key the keyboard delivered during the write. Whatever
        // of that Go has not seen goes up as an edit at the new epoch.
        let now = text
        if now != value { send(now) }
    }

    /// Writes `next` over the field's text as ONE replacement of the span
    /// that differs (extended to the caret when the caret follows it, see
    /// below), through UITextInput, which is how the keyboard itself edits
    /// the document.
    ///
    /// # Why not assign `text`
    ///
    /// Measured on the iOS 26.5 simulator, typing into 2.3's
    /// UPPERCASE field with one XCUITest `typeText`, logging this method:
    ///
    ///	  local "HEllo"  next "HELLo"  caret 5
    ///	  text = "HELLo"; caret = 5
    ///	  read back:     "HELLo w"     caret 5     ← " w" arrived inside the write
    ///
    /// Assigning `text` makes UIKit deliver the keys its keyboard session had
    /// queued, there and then, inside the assignment, and without an
    /// editingChanged for them. They went in at the end, and the caret this
    /// method then set from its own arithmetic put the rest of the typing in
    /// front of them: "hello world" came out "HELLO ORLDW".
    ///
    /// A replacement of the differing span is a small edit the keyboard
    /// session can follow, and it tells this method where the caret belongs:
    /// an edit before the caret shifts it, an edit after it leaves it.
    /// "HEllo" to "HELLo" replaces "ll" with "LL" and the caret stays at 5. A
    /// committed TagInput draft replaces "beta," with "" and the caret comes
    /// back with the "ga" typed after it. A key delivered inside the write is
    /// found by reading the text back, and the caret goes after it.
    ///
    /// `applying` is up for the duration: the replacement is Go's text, not
    /// the user's, and must not leave as an edit through editingChanged.
    /// applyValue sends what the write leaves behind instead.
    private func write(_ next: String) {
        let current = text
        guard current != next else { return }
        guard let input else { return }
        let a = Array(current.utf16), b = Array(next.utf16)
        // The span replaced, chosen so the caret lands where it belongs with
        // no move after the edit. UITextInput's `replace` leaves the caret at
        // the end of the replacement, and a correction made afterwards is too
        // late: the keyboard inserts a key it was holding at the caret the
        // replacement left. Logged on the simulator, with 2.3's UPPERCASE:
        //
        //	"HELlo", caret 5 → replace "l" with "L" → caret 4 → set to 5
        //	" " arrived between the two, at 4          → "HELL o"
        //
        // So when the caret is at or after the change, which is where it is
        // when Go transforms the key just typed, the span is extended to end
        // at the caret, and the replacement leaves the caret there by itself.
        // A change after the caret or around it is rarer and keeps a
        // correction, by the rule rebaseMapOffset states for the replay: the
        // caret stays put before the change, and inside a change that kept
        // its length (capitalizing words: "hellox| world" → "Hellox| World",
        // one span from the H to the W), and goes to the end of Go's new text
        // only when it sat inside text Go replaced with text of another
        // length, where there is no telling. Sending it to the span's end
        // there too put the next keys after the W: "Hellox Wyzorld".
        //
        // The arithmetic is carryPlan (GrMobTextEdits.swift), which is
        // internal/rebasefixture's Carry and is run against its table by
        // ios/verify; this method owns only the UIKit half.
        let plan = carryPlan(a, b, caret: caretOffset(input) ?? a.count)
        let delta = b.count - a.count
        let start = plan.start, end = plan.end, caret = plan.caret
        // [start, end) in the field's text is [start, end + delta) in next:
        // both ends sit in text the two share, the end counted from the back.
        let replacement = String(decoding: b[start..<(end + delta)], as: UTF16.self)

        applying = true
        defer {
            applying = false
            (input as? GrMobTextAreaView)?.refreshPlaceholder()
        }
        if let from = input.position(from: input.beginningOfDocument, offset: start),
           let to = input.position(from: input.beginningOfDocument, offset: end),
           let range = input.textRange(from: from, to: to) {
            input.replace(range, withText: replacement)
        } else {
            setText(next)
        }

        // Keys delivered inside the write are the user's typing, and the
        // caret goes after them, wherever UIKit put them: the span where the
        // text read back differs from `next` is theirs.
        let after = Array(text.utf16)
        if after == b {
            if caretOffset(input) != caret { setCaret(input, caret) }
        } else {
            let m = min(after.count, b.count)
            var suffixBack = 0
            while suffixBack < m && after[after.count - 1 - suffixBack] == b[b.count - 1 - suffixBack] {
                suffixBack += 1
            }
            setCaret(input, after.count - suffixBack)
        }
    }

    /// The end of the selection, in UTF-16 units from the start.
    private func caretOffset(_ input: UIView & UITextInput) -> Int? {
        guard let range = input.selectedTextRange else { return nil }
        return input.offset(from: input.beginningOfDocument, to: range.end)
    }

    private func setCaret(_ input: UIView & UITextInput, _ offset: Int) {
        guard let at = input.position(from: input.beginningOfDocument, offset: offset) else { return }
        input.selectedTextRange = input.textRange(from: at, to: at)
    }

    /// One core.Focus or core.DismissKeyboard.
    ///
    /// Epoch 0 means no command has ever been issued. A field that mounts
    /// while it is already the target takes the caret, because "push a screen
    /// and put the cursor in its search box" issues the command one pass
    /// before the field exists. "blur" is guarded on this field holding the
    /// caret, and "" (another field is the target) does nothing: focusing
    /// that one already takes the caret from here.
    func applyFocus(epoch: Int, action: String) {
        focus.apply(epoch: epoch, action: action, to: input)
    }

    // MARK: The field -> Go

    @objc func editingChanged() {
        edited()
    }

    func textViewDidChange(_ textView: UITextView) {
        (textView as? GrMobTextAreaView)?.refreshPlaceholder()
        edited()
    }

    private func edited() {
        // Go's own text being written (see `write`) is not an edit.
        guard !applying else { return }
        // Marked text is the input method's, not yet the user's: it goes up
        // when it is committed, which is another change.
        guard input?.markedTextRange == nil else { return }
        send(text)
    }

    /// Every edit leaves by this one path, so the ledger records exactly what
    /// Go was sent and under which epoch.
    private func send(_ value: String) {
        guard !onChange.isEmpty, let runtime else { return }
        ledger.sent(runtime.textEdited(onChange, value, epoch: ledger.epoch), value)
    }

    // MARK: Focus edges and submit

    func textFieldDidBeginEditing(_ textField: UITextField) { began() }
    func textFieldDidEndEditing(_ textField: UITextField) { ended() }
    func textViewDidBeginEditing(_ textView: UITextView) { began() }
    func textViewDidEndEditing(_ textView: UITextView) { ended() }

    /// The field becomes the user's: editing starts from Go's value, and the
    /// ledger from Go's epoch. The seeding goes first, because the onFocus
    /// dispatch can land a render before this returns.
    private func began() {
        if text != upstream { setText(upstream) }
        ledger.reset(upstream, epoch: upstreamEpoch)
        if let input { GrMobKeyboardReveal.shared.focused(input) }
        if !onFocus.isEmpty { runtime?.click(onFocus) }
    }

    /// Both edges ride the void channel, like onSubmit. None is sent at mount:
    /// a field that never had the caret never loses it.
    private func ended() {
        if let input { GrMobKeyboardReveal.shared.blurred(input) }
        if !onBlur.isEmpty { runtime?.click(onBlur) }
    }

    /// Return dispatches onSubmit as a plain void event, the same channel as a
    /// Button tap, and gives up the caret, as the SwiftUI field did on submit.
    /// A field that should keep it (TagInput, a focus order's next field) is
    /// focused by Go's own core.Focus, which arrives as a command.
    func textFieldShouldReturn(_ textField: UITextField) -> Bool {
        if !onSubmit.isEmpty { runtime?.click(onSubmit) }
        textField.resignFirstResponder()
        return false
    }
}

/// Scrolls a focused field above the software keyboard (N-102).
///
/// # Why this exists
///
/// core.KeyboardAware's doc leans on "SwiftUI's ScrollView" scrolling the
/// focused field into view once the viewport ends above the keyboard. SwiftUI
/// does that for its own TextField, whose focus it tracks. This field is a
/// UIKit view in a UIViewRepresentable (see GrMobTextField for why), and
/// SwiftUI neither knows it took focus nor moves the scroll view for it. A
/// field low on a scrolled page was simply covered. Seen on the iOS 26.5
/// simulator with the soft keyboard up (2026-10-10): lesson 4.37's last grid
/// row, at y 756 of an 874pt screen, opened its editor under a keyboard whose
/// top was at 583, and the editor was not hittable. Compose's field brings
/// itself into view, so the same row sits just above Gboard there.
///
/// # What it does
///
/// It remembers the focused GrMob field and the keyboard's frame. When the
/// keyboard has finished showing or moving, or a field takes focus while the
/// keyboard is already up (Next from one field to the one below), it walks
/// the field's ancestors. Every one that is a UIScrollView with more content
/// than height is scrolled the least amount that puts the field, plus a
/// margin, inside the part of it that the keyboard and its bars do not cover.
///
///	  scroll view ┌──────────────┐
///	              │              │
///	              │   visible    │ ← bounds, less adjustedContentInset,
///	              │              │   less the keyboard where it overlaps
///	   keyboard → ├──────────────┤
///	              │ ▒▒ field ▒▒  │ → scrolled up by (field.maxY + margin
///	              └──────────────┘   − visible.maxY), clamped to the content
///
/// "Did" rather than "will": by then SwiftUI has applied the keyboard's
/// safe-area inset to the page, so the scroll view's frame and insets are the
/// final ones the arithmetic needs. The innermost scroller goes first, so a
/// field in a nested Scroll is brought into its own viewport and then that
/// viewport into the page's. A horizontal strip (EditableGrid's) has no extra
/// height and is skipped. A field already in view moves nothing.
final class GrMobKeyboardReveal {
    static let shared = GrMobKeyboardReveal()

    /// Space kept between the field and the keyboard, so the field does not
    /// sit flush against the suggestion strip.
    private let margin: CGFloat = 16

    private weak var field: UIView?
    /// The keyboard's frame in screen coordinates, or nil while it is down.
    private var keyboard: CGRect?

    private init() {
        let center = NotificationCenter.default
        center.addObserver(forName: UIResponder.keyboardDidShowNotification, object: nil, queue: .main) { [weak self] note in
            self?.keyboardMoved(note)
        }
        center.addObserver(forName: UIResponder.keyboardDidChangeFrameNotification, object: nil, queue: .main) { [weak self] note in
            self?.keyboardMoved(note)
        }
        center.addObserver(forName: UIResponder.keyboardDidHideNotification, object: nil, queue: .main) { [weak self] _ in
            self?.keyboard = nil
        }
    }

    /// A GrMob field took focus. With the keyboard already up there is no
    /// show notification to wait for, so the reveal is made on the next turn
    /// of the main loop, once the focus change has laid out.
    func focused(_ view: UIView) {
        field = view
        guard keyboard != nil else { return }
        DispatchQueue.main.async { [weak self, weak view] in
            guard let self, let view, self.field === view else { return }
            self.reveal(view)
        }
    }

    /// A GrMob field lost focus. Only the field that is remembered is
    /// forgotten: the next field's begin can arrive before this one's end.
    func blurred(_ view: UIView) {
        if field === view { field = nil }
    }

    private func keyboardMoved(_ note: Notification) {
        guard let frame = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
        keyboard = frame
        if let field, field.isFirstResponder { reveal(field) }
    }

    private func reveal(_ view: UIView) {
        guard let window = view.window, let keyboard else { return }
        // The keyboard's frame arrives in screen coordinates. The window's
        // coordinate space converts it, which also covers an iPad window that
        // is not full screen.
        let keyboardInWindow = window.convert(keyboard, from: window.screen.coordinateSpace)
        var ancestor = view.superview
        while let current = ancestor {
            if let scroll = current as? UIScrollView,
               scroll.contentSize.height > scroll.bounds.height + 1 {
                scrollToShow(view, in: scroll, keyboard: keyboardInWindow)
            }
            ancestor = current.superview
        }
    }

    /// The least scroll of `scroll` that puts `view` (plus margin) inside the
    /// part of it neither its insets nor the keyboard cover. Upwards only
    /// when the field is above that part, downwards only when below.
    private func scrollToShow(_ view: UIView, in scroll: UIScrollView, keyboard: CGRect) {
        let target = view.convert(view.bounds, to: scroll).insetBy(dx: 0, dy: -margin)
        let insets = scroll.adjustedContentInset
        var visible = scroll.bounds.inset(by: UIEdgeInsets(top: insets.top, left: 0, bottom: insets.bottom, right: 0))
        let keyboardInScroll = scroll.convert(keyboard, from: nil)
        if keyboardInScroll.minY < visible.maxY && keyboardInScroll.maxY > visible.minY {
            visible.size.height = max(0, keyboardInScroll.minY - visible.minY)
        }
        var delta: CGFloat = 0
        if target.height > visible.height || target.minY < visible.minY {
            delta = target.minY - visible.minY
        } else if target.maxY > visible.maxY {
            delta = target.maxY - visible.maxY
        }
        guard abs(delta) > 0.5 else { return }
        let lowest = -insets.top
        let highest = max(lowest, scroll.contentSize.height + insets.bottom - scroll.bounds.height)
        let y = min(max(scroll.contentOffset.y + delta, lowest), highest)
        scroll.setContentOffset(CGPoint(x: scroll.contentOffset.x, y: y), animated: true)
    }
}

#else

import SwiftUI

/// The non-iOS build. Renderer.swift's dispatch names this type on every
/// platform, and the macOS typecheck in ios/verify compiles these files
/// without UIKit. The value, drawn and not editable: an NSTextField is a
/// different control with a different responder chain, and inventing one to
/// satisfy a typecheck would be shipping an unexercised field. The code
/// editor's stub takes the same shape for the same reason.
struct GrMobTextField: View {
    let node: GrMobNode
    let grow: GrMobGrow
    var password = false
    var numeric = false
    var multiline = false

    var body: some View {
        Text(password ? "" : node.stringProp("value"))
            .grMobBox(node.style, grow: grow)
    }
}

#endif
