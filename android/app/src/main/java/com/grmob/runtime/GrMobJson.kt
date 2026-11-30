package com.grmob.runtime

// A JSON reader for the payloads Go sends, and nothing else.
//
// # Why the runtime has its own
//
// Every tree and patch batch used to be decoded twice, both times on the main
// thread: org.json built a JSONObject/JSONArray DOM of the whole payload, and
// GrMobNode.parse then walked that DOM and copied it again into nodes and
// LinkedHashMaps. Startup.kt measured the pair at 249ms + 185ms for the
// tutorial's 53KB contents screen on the emulator, against 6ms for the same
// bytes on the iOS simulator, and it was paid again on every navigation's
// "replace" (plan P5).
//
// This reads the payload once, straight into whatever the caller builds (see
// GrMobPatches.kt), on the runtime's decode thread rather than the main one.
//
// The plan named android.util.JsonReader for the streaming. It is not used,
// for two reasons:
//
//  1. It is Android SDK. On a plain JVM android.jar is stubs that throw, so
//     android/verify could not execute the decoder the app runs, and the
//     transcript replay there (plan R9m) would be a replay of some other
//     decoder. This file imports nothing, so the harness compiles it as is.
//  2. The payload is already a String (gomobile hands one over), and
//     JsonReader reads a java.io.Reader through its own char buffer. Indexing
//     the String directly is the same work without the copy.
//
// # What it accepts
//
// RFC 8259 JSON as Go's encoding/json writes it, strictly enough that a
// payload which is not JSON fails loudly (GrMobJsonException) rather than
// decoding to something plausible: a missing comma, a trailing comma, a bare
// word, or text after the document all throw. Two leniencies, both harmless
// for a producer that never exercises them: a raw control character inside a
// string is kept rather than refused, and a duplicate object key keeps the
// last value.
//
// # Numbers keep org.json's types
//
// The renderer reads props as `Number` and converts, but a value's runtime
// type is still observable (a Map's equals, a `when` on the class), so
// numbers decode to exactly what org.json gave the runtime before this file:
//
//     no '.', 'e' or 'E', fits an Int   ->  Int
//     no '.', 'e' or 'E', fits a Long   ->  Long
//     anything else                     ->  Double
//
// which is JSONTokener.readLiteral's rule. android/verify holds the rule to
// numbers Go encoded.

/** A payload that is not the JSON the reader was asked for. [offset] is where it went wrong. */
class GrMobJsonException(message: String, val offset: Int) : RuntimeException("$message at offset $offset")

/**
 * A pull reader over one JSON document held in a String.
 *
 * The API is recursive descent rather than a token stream: [readObject] and
 * [readArray] drive the loop and hand the caller each name or element, and
 * the caller must read exactly one value for each, with [readValue],
 * [readString], [skipValue] or a nested call. That keeps the separators and
 * nesting in one place (here), and makes "read one value" impossible to get
 * wrong by half: a caller that reads nothing for a name has the comma check
 * fail at once, at the right offset.
 *
 * Not thread-safe, and not meant to be: one reader decodes one payload on one
 * thread and is dropped.
 */
class GrMobJsonReader(private val src: String) {
    private var pos = 0

    /**
     * The next significant character without consuming it, or '\u0000' at the
     * end of input. Lets a caller branch on a value's kind: '{' an object, '['
     * an array, '"' a string, 'n' a null, and so on.
     */
    fun peek(): Char {
        skipSpace()
        return if (pos < src.length) src[pos] else '\u0000'
    }

    /** Consumes a `null` if one is next, and answers whether it did. */
    fun nextIsNull(): Boolean {
        if (peek() != 'n') return false
        literal("null")
        return true
    }

    /**
     * Reads one object, calling [field] with each name. [field] must read that
     * name's value, and only it.
     */
    fun readObject(field: (String) -> Unit) {
        expect('{')
        if (peek() == '}') {
            pos++
            return
        }
        while (true) {
            if (peek() != '"') fail("expected a field name")
            val name = readString()
            expect(':')
            field(name)
            when (next()) {
                ',' -> continue
                '}' -> return
                else -> fail("expected ',' or '}' after a field", pos - 1)
            }
        }
    }

    /** Reads one array, calling [element] once per element; it must read that element, and only it. */
    fun readArray(element: () -> Unit) {
        expect('[')
        if (peek() == ']') {
            pos++
            return
        }
        while (true) {
            element()
            when (next()) {
                ',' -> continue
                ']' -> return
                else -> fail("expected ',' or ']' after an element", pos - 1)
            }
        }
    }

    /** Reads one string value. */
    fun readString(): String {
        expect('"')
        // The common case has no escapes at all, and is one substring.
        val start = pos
        while (pos < src.length) {
            val c = src[pos]
            if (c == '"') {
                pos++
                return src.substring(start, pos - 1)
            }
            if (c == '\\') break
            pos++
        }
        // An escape: copy what was scanned, then decode the rest char by char.
        val out = StringBuilder(pos - start + 16)
        out.append(src, start, pos)
        while (pos < src.length) {
            val c = src[pos++]
            when (c) {
                '"' -> return out.toString()
                '\\' -> {
                    if (pos >= src.length) break
                    when (val e = src[pos++]) {
                        '"', '\\', '/' -> out.append(e)
                        'b' -> out.append('\b')
                        'f' -> out.append('\u000C')
                        'n' -> out.append('\n')
                        'r' -> out.append('\r')
                        't' -> out.append('\t')
                        // One UTF-16 unit. A character outside the BMP arrives
                        // as two escapes (a surrogate pair), and appending each
                        // unit as it comes is what reassembles it: a Kotlin
                        // String is UTF-16 too. Go writes such characters raw,
                        // but escapes <, >, & and U+2028/9 this way.
                        'u' -> {
                            if (pos + 4 > src.length) fail("truncated \\u escape")
                            var code = 0
                            for (i in 0 until 4) {
                                val d = src[pos + i].digitToIntOrNull(16) ?: fail("bad \\u escape", pos + i)
                                code = code * 16 + d
                            }
                            pos += 4
                            out.append(code.toChar())
                        }
                        else -> fail("bad escape \\$e", pos - 1)
                    }
                }
                else -> out.append(c)
            }
        }
        fail("unterminated string", start - 1)
    }

    /**
     * Reads any value into plain Kotlin: a LinkedHashMap for an object (key
     * order kept, as org.json kept it), an ArrayList for an array, a String, a
     * Boolean, a number typed as the file comment describes, or null. This is
     * the shape GrMobNode's props have always had.
     */
    fun readValue(): Any? = when (peek()) {
        '{' -> {
            val map = LinkedHashMap<String, Any?>()
            readObject { name -> map[name] = readValue() }
            map
        }
        '[' -> {
            val list = ArrayList<Any?>()
            readArray { list.add(readValue()) }
            list
        }
        '"' -> readString()
        't' -> {
            literal("true")
            true
        }
        'f' -> {
            literal("false")
            false
        }
        'n' -> {
            literal("null")
            null
        }
        '\u0000' -> fail("unexpected end of input")
        else -> readNumber()
    }

    /** Reads one value of any kind and drops it. */
    fun skipValue() {
        readValue()
    }

    /** Asserts that nothing but whitespace follows the document. */
    fun end() {
        if (peek() != '\u0000') fail("unexpected text after the document")
    }

    private fun readNumber(): Any {
        val start = pos
        var integral = true
        if (pos < src.length && src[pos] == '-') pos++
        val digits = pos
        while (pos < src.length) {
            val c = src[pos]
            when {
                c in '0'..'9' || c == '+' || c == '-' -> {}
                c == '.' || c == 'e' || c == 'E' -> integral = false
                else -> break
            }
            pos++
        }
        // The scan above is permissive about where signs and dots fall; the
        // conversions below are not, so "1-2" or "1.2.3" still fails, just one
        // step later. A literal with no digit at all (a bare '-', or a word
        // like "nan") is refused here, where the offset is still useful.
        if (pos == digits || src[digits] !in '0'..'9') fail("expected a value", start)
        val literal = src.substring(start, pos)
        if (integral) {
            val n = literal.toLongOrNull()
            if (n != null) {
                return if (n in Int.MIN_VALUE..Int.MAX_VALUE) n.toInt() else n
            }
            // Past a Long: org.json falls through to a Double too.
        }
        return literal.toDoubleOrNull() ?: fail("bad number $literal", start)
    }

    private fun literal(word: String) {
        skipSpace()
        if (!src.startsWith(word, pos)) fail("expected $word")
        pos += word.length
    }

    private fun expect(c: Char) {
        if (next() != c) fail("expected '$c'", pos - 1)
    }

    /** Consumes and returns the next significant character, '\u0000' at the end. */
    private fun next(): Char {
        skipSpace()
        return if (pos < src.length) src[pos++] else '\u0000'
    }

    private fun skipSpace() {
        while (pos < src.length) {
            when (src[pos]) {
                ' ', '\n', '\r', '\t' -> pos++
                else -> return
            }
        }
    }

    private fun fail(message: String, at: Int = pos): Nothing = throw GrMobJsonException(message, at)
}

/**
 * One decoded JSON object, read through org.json's accessors.
 *
 * GrMobStyle.parse was written against JSONObject, and the defaults and
 * coercions of optInt, optDouble and the rest are part of what it means: a
 * missing key is a zero, a Double read as an Int truncates, a number read as
 * a String is its decimal text. This carries those rules over to the
 * LinkedHashMap [GrMobJsonReader.readValue] produces, under the same names,
 * so the style decoder reads exactly as it did and needs no second copy.
 *
 * The one divergence is a JSON null in a string field: org.json's optString
 * gives "null" (String.valueOf(JSONObject.NULL)), this gives the fallback.
 * core.Style's strings are Go strings, which are never null.
 */
class GrMobJsonFields(private val map: Map<String, Any?>) {
    fun optString(name: String, fallback: String = ""): String = when (val v = map[name]) {
        null -> fallback
        is String -> v
        else -> v.toString()
    }

    fun optDouble(name: String, fallback: Double): Double = when (val v = map[name]) {
        is Number -> v.toDouble()
        is String -> v.toDoubleOrNull() ?: fallback
        else -> fallback
    }

    fun optInt(name: String, fallback: Int): Int = when (val v = map[name]) {
        is Number -> v.toInt()
        // org.json parses a string as a double and truncates it.
        is String -> v.toDoubleOrNull()?.toInt() ?: fallback
        else -> fallback
    }

    fun optBoolean(name: String, fallback: Boolean): Boolean = when (val v = map[name]) {
        is Boolean -> v
        is String -> when {
            v.equals("true", ignoreCase = true) -> true
            v.equals("false", ignoreCase = true) -> false
            else -> fallback
        }
        else -> fallback
    }

    /** The named field if it is an object, else null; org.json's optJSONObject. */
    @Suppress("UNCHECKED_CAST")
    fun optJSONObject(name: String): GrMobJsonFields? =
        (map[name] as? Map<String, Any?>)?.let(::GrMobJsonFields)
}
