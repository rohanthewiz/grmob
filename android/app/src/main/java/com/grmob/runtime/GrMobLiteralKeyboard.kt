package com.grmob.runtime

import android.text.InputType
import android.view.inputmethod.EditorInfo
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.ExperimentalComposeUiApi
import androidx.compose.ui.platform.InterceptPlatformTextInput
import androidx.compose.ui.platform.PlatformTextInputInterceptor
import androidx.compose.ui.platform.PlatformTextInputMethodRequest

/**
 * Tells the keyboard to leave what is typed in [content]'s field alone, when
 * [literal]: core.Autocorrect(false), and every core.CodeEditor.
 *
 * # Why Compose's own option is not enough
 *
 * `KeyboardOptions(autoCorrectEnabled = false)` only leaves
 * TYPE_TEXT_FLAG_AUTO_CORRECT out of the field's input type, and an input type
 * without it is what a plain EditText has. Gboard corrects those: with the
 * option off, lesson 2.3's field was given "teh" and a space and held "teg",
 * a word Gboard had learned a minute before (API 36 emulator). The flag that
 * asks for no corrections is a different one:
 *
 * ```
 *   core.Autocorrect            input type                     Gboard on space
 *   (true)                      TEXT | AUTO_CORRECT            corrects
 *   (false), Compose alone      TEXT                           corrects
 *   (false), with this          TEXT | NO_SUGGESTIONS          leaves it
 * ```
 *
 * NO_SUGGESTIONS also empties the suggestion strip, which is what
 * `autocorrectionType = .no` does to iOS's, so the two natives agree.
 *
 * # How
 *
 * KeyboardOptions has no way to say it, so the request a text field makes to
 * open the keyboard is wrapped, and the flag added to the EditorInfo the field
 * has just filled in. A keyboard is free to ignore it, as it is every input
 * type.
 *
 * [content] is always inside the interceptor, literal or not. An `if` round it
 * would make the field a different one in the composition when the prop
 * changes, and it would lose its focus and its caret. Changing the interceptor
 * only restarts the keyboard's session, which is what brings the new flag into
 * force on a field that already has focus. The wrapper adds no layout node, so
 * the field is still its parent's direct child (a Row's weight reaches it).
 */
@OptIn(ExperimentalComposeUiApi::class)
@Composable
internal fun GrMobLiteralKeyboard(literal: Boolean, content: @Composable () -> Unit) {
    val interceptor = remember(literal) {
        PlatformTextInputInterceptor { request, next ->
            next.startInputMethod(
                if (!literal) request
                else PlatformTextInputMethodRequest { info ->
                    // First, because this is the call that fills `info` in.
                    request.createInputConnection(info).also { info.addNoSuggestions() }
                }
            )
        }
    }
    InterceptPlatformTextInput(interceptor, content)
}

/**
 * Only on a text input type. The flag's bit belongs to the TEXT class, and a
 * number or phone field has nothing to correct.
 */
private fun EditorInfo.addNoSuggestions() {
    if (inputType and InputType.TYPE_MASK_CLASS == InputType.TYPE_CLASS_TEXT) {
        inputType = inputType or InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
    }
}
