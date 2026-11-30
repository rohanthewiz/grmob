#!/bin/sh
# Drills android/verify's two gradle-cache remedy sentences: start from a cache
# that has never been filled, meet each skip in turn, run the command it names,
# and require the next answer to have moved on.
#
# See internal/gateharness/remedy.sh for the shape and for the hole it closes.
# This is the pass those sentences were WRONG in — gate.sh records it: both
# compiler skips once named a gradle task that fetches no compiler, so a reader
# who met either skip, ran what it said and tried again met the same skip. The
# table in gate_test.sh could not have caught it, and cannot now; only running
# the remedy on a machine that has the fault can.
#
# # Why a scratch GRADLE_USER_HOME
#
# It is the fault, arranged. Both sentences are about a cache this build has
# never filled, and the only honest way to be in that state on a machine that
# has filled it is a cache of one's own. Nothing else here is stripped: the
# SDK, the JDK and the network are the machine's, because those are the things
# the sentences assume a reader HAS.
#
# It is also what makes this a CI job rather than something run.sh does. A cold
# gradle home downloads a Gradle distribution and a compile classpath before it
# can answer anything, which is minutes and a network — the two costs
# android/verify's `--offline` stance exists to keep out of the pass itself.
#
# # The order, which is the gate's own
#
# kotlin_source_verdict asks java, then the SDK, then the classpath, then the
# compiler, then the Compose plugin. A cold cache fails the classpath question
# first, so the drill meets that sentence, runs its command, and is then failed
# by the NEXT question — which is the compiler, with the second sentence. Two
# remedies, in the order a reader on a cold machine actually meets them, with
# the second only reachable because the first one worked.
#
# # And then lint's
#
# lint.sh has a third gradle-cache sentence (N-157). Lint had never run in CI:
# it skipped with a sentence that named no remedy, and the job stayed green.
# That sentence now names `:app:lintDebug`, run once with a network, and it is
# drilled last, on the same cold cache. It is independent of the two above:
# their remedies fetch a compile classpath and a compiler, and neither of them
# is what lint lacks.
#
# It needs app/libs/grmob.aar, because lint.sh asks for that before it asks
# gradle anything, so on a checkout with no aar the sentence cannot be reached.
# This half is skipped there and says so; the other two need no aar and still
# run. CI runs this drill after the bind for that reason.
#
# # What this does not drill
#
# The JVM harness gate's compiler skip, which names the same
# `:app:fetchKotlinCompiler`. Its command is therefore drilled here and its
# PASS is not: run.sh's harness arm is a separate script with a separate
# toolchain question in front of it (a kotlinc on PATH takes a different
# branch entirely), and a drill that ran it would be arranging two machines at
# once. What is established here is that the command those sentences name does
# what they say it does.
set -eu
cd "$(dirname "$0")"

. ../../internal/gateharness/remedy.sh

# The drill's own preconditions, and they are the things the sentences assume
# the reader has rather than the things they tell the reader to get. Skips
# rather than failures, for the reason the gate being drilled skips: these are
# facts about the machine.
if ! command -v java > /dev/null 2>&1; then
    echo "SKIP: the android remedy drill (no java; the remedies are gradle tasks)"
    exit 0
fi
sdk="${ANDROID_HOME:-}"
if [ -z "$sdk" ] && [ -f ../local.properties ]; then
    sdk=$(sed -n 's/^sdk\.dir=//p' ../local.properties | tail -1)
fi
if [ -z "$sdk" ] || [ ! -d "$sdk/platforms" ]; then
    echo "SKIP: the android remedy drill (no Android SDK; export ANDROID_HOME)"
    exit 0
fi

cold="$(mktemp -d)"
export GRADLE_USER_HOME="$cold"

# cleanup runs once, on the way out, and must never fail a drill that passed
# (plan R9o). Under set -e a command that fails inside an EXIT trap becomes the
# script's exit status, in sh, bash and dash alike, so a drill that had
# printed its last OK still failed the job: CI run 40020908087, in this trap.
# What failed was the rm. sources.sh runs gradle *with* its daemon, under this
# GRADLE_USER_HOME, and that daemon goes on writing its log and registry into
# $cold while rm -rf empties it, which ends in "Directory not empty". So the
# daemon is stopped first, and only if one ran: `gradlew --stop` against a
# cache with no distribution in it would download one. Then the directory
# goes, and neither step may fail the run. ${cold:?} rather than $cold: an
# empty value aborts the rm instead of widening it.
#
# INT and TERM exit, which runs this through the EXIT trap. Trapping them to
# the removal directly, as before, deleted $cold and then carried on running
# the drill without it.
cleanup() {
    if [ -d "${cold:?}/daemon" ]; then
        ../gradlew --stop > /dev/null 2>&1 || true
    fi
    rm -rf "${cold:?}" 2> /dev/null || true
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

classpath_skip="gradle did not resolve a compile classpath"
compiler_skip="the gradle cache has no Kotlin compiler"
sources_ok="compile against the classpath gradle resolves, with the Compose compiler plugin"

echo "the Kotlin source pass, against a gradle cache that has never been filled:"
remedy_run sh ./sources.sh
remedy_ran "the faulted pass"
remedy_faulted "the unresolved-classpath skip" "$classpath_skip"

echo "running what that sentence says — :app:printVerifyClasspath:"
../gradlew --no-daemon -q -p .. :app:printVerifyClasspath > /dev/null

echo "the same pass again:"
remedy_run sh ./sources.sh
remedy_ran "the half-remedied pass"
remedy_gone "the unresolved-classpath skip" "$classpath_skip"
# The next question in the gate's own order, which is only reachable because
# the first remedy worked. A cold cache has no compiler either, so meeting
# this sentence here is the drill's evidence that the classpath one cleared.
remedy_faulted "the missing-compiler skip" "$compiler_skip"

echo "running what THAT sentence says — :app:fetchKotlinCompiler:"
# Quietened like the classpath remedy above: the task prints every jar it
# fetched (ten lines of cache paths on the first local run of this drill), and
# what the drill reports is the pass's answer afterwards, not the fetch.
../gradlew --no-daemon -q -p .. :app:fetchKotlinCompiler > /dev/null

echo "and the pass once more:"
remedy_run sh ./sources.sh
remedy_ran "the remedied pass"
remedy_gone "the missing-compiler skip" "$compiler_skip"
remedy_fixed "the Kotlin source compile" "$sources_ok"

# Lint's sentence. Everything above leaves the cache with a compile classpath and
# a compiler and nothing else lintDebug asks for (the lint tool, aapt2, the
# runtime classpath, the Kotlin build tools), so lint is still faulted here
# without anything being stripped for it.
lint_skip="the gradle cache lacks something lintDebug needs"
lint_ok="OK: Android lint found no errors"
verdict_ok="both of android/verify's gradle-cache skips name a command that clears them, run on a cache that has never been filled (lint's was not drilled: no app/libs/grmob.aar)"
if [ -f ../app/libs/grmob.aar ]; then
    echo "Android lint, against the same cache:"
    remedy_run sh ./lint.sh
    remedy_ran "the faulted lint pass"
    remedy_faulted "the lint cache skip" "$lint_skip"

    echo "running what that sentence says — :app:lintDebug, with a network:"
    # Not under set -e. Lint's own errors end the remedy with a non-zero exit
    # too, and they are the pass's verdict, not this drill's subject: the cache
    # is filled either way. Gradle's tail is printed on failure, so a remedy
    # that could not fetch is visible above the remedy_gone report it leads to.
    if ! ../gradlew --no-daemon -q -p .. :app:lintDebug > "$cold/lint-remedy.log" 2>&1; then
        echo "  (the remedy exited non-zero; the end of what gradle said:)"
        tail -8 "$cold/lint-remedy.log" | sed 's/^/    /'
    fi

    echo "and lint once more:"
    remedy_run sh ./lint.sh
    remedy_ran "the remedied lint pass"
    remedy_gone "the lint cache skip" "$lint_skip"
    # Either of lint's verdicts is lint having run, which is all this asks.
    # A tree with lint errors is reported by run.sh's own lint pass, and
    # failing the drill on it would blame the sentence for the code.
    case "$remedy_output" in
        *"FAIL: Android lint reported errors"*) ;;
        *) remedy_fixed "the lint run" "$lint_ok" ;;
    esac
    verdict_ok="all three of android/verify's gradle-cache skips name a command that clears them, run on a cache that has never been filled"
else
    echo "SKIP: the lint half of this drill (no app/libs/grmob.aar, and lint.sh asks for one before it asks gradle anything; android/build.sh makes it)"
fi

remedy_verdict "android/verify's remedy drill" "$verdict_ok"
