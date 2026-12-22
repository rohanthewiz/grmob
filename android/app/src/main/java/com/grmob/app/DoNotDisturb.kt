package com.grmob.app

import android.Manifest
import android.app.AlarmManager
import android.app.AutomaticZenRule
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.media.AudioManager
import android.net.Uri
import android.os.Build
import android.os.SystemClock
import android.service.notification.Condition
import android.service.notification.ZenPolicy
import android.util.Log
import androidx.annotation.RequiresApi
import org.json.JSONObject

/**
 * The Android half of core.SetDoNotDisturb (core/donotdisturb.go).
 *
 *   core.SetDoNotDisturb  ──▶ "do_not_disturb" {command: "start", id, until, priority, others}
 *   core.StopDoNotDisturb ──▶ "do_not_disturb" {command: "stop", id}
 *
 * priority and others are each "silent" or "vibrate"; Go never sends others
 * louder than priority.
 *
 * # Two switches make one answer
 *
 * Do Not Disturb decides who gets through. Whether what gets through rings or
 * vibrates is the ringer mode, a separate setting. So a group's "vibrate" is
 * both: the group is let through, and the ringer is not loud.
 *
 *   priority   others     who gets through (calls, messages)
 *   ────────   ────────   ───────────────────────────────────────────────────
 *   silent     silent     nobody
 *   vibrate    silent     starred contacts, and conversations marked as priority
 *   vibrate    vibrate    everybody
 *
 *   ringer found   for the session   at the end
 *   ────────────   ───────────────   ──────────────────────────────────────────
 *   loud           vibrate           loud again, unless someone changed it since
 *   vibrate        left alone        —
 *   silent         left alone        —
 *
 * A loud ringer goes to vibrate even when both groups are silent, because one
 * kind of call gets past them: a second one from the same number within fifteen
 * minutes. Whether it may is the user's own Do Not Disturb setting, on unless
 * they turned it off, and it is not overridden here, since it is how someone
 * reaches them in an emergency. It should buzz, though, and not ring aloud in
 * the middle of what the phone was silenced for.
 *
 * A silent ringer stays silent although a group was set to vibrate, because it
 * could not be put back: an app that sets the ringer to silent switches the
 * user's own Do Not Disturb on (ZenModeHelper, RINGER_MODE_SILENT), and nothing
 * would ever switch it off.
 *
 * Alarms and media are let through in every row, or a timer's own ring would
 * be among the things it silenced. Reminders, events and touch sounds are not.
 *
 * # A rule of the app's own (API 29+)
 *
 * The app adds an [AutomaticZenRule] carrying the policy above, switches it on,
 * and removes it at the end. The user's own Do Not Disturb settings are never
 * written to: the system combines every rule that is on and applies the
 * strictest answer, and removing ours leaves theirs exactly as it was. The rule
 * shows in Settings under the app's name, the user can switch it off from there
 * or from quick settings, and the system deletes it if the app is uninstalled.
 *
 * Below 29 a rule cannot carry a policy, so there [legacyOn] sets the one
 * global filter and policy, and [legacyOff] puts back what was there.
 *
 * # The order of the two switches matters
 *
 * An app that sets the ringer to vibrate while Do Not Disturb is on switches Do
 * Not Disturb *off*, the user's included: the system reads "make it vibrate" as
 * "I want to be disturbed again" (ZenModeHelper, ringerModeExternal). And while
 * it is on, getRingerMode answers silent whatever the ringer is set to. So the
 * ringer is only read or written while nothing is on:
 *
 *   start   loud ringer to vibrate, and noted ─▶ rule on
 *   end     rule removed ─▶ ringer loud, if it is still where we put it
 *
 * If the user already has Do Not Disturb on, the ringer is left alone, and
 * their setting — the stricter one, or it would not matter — is what holds.
 *
 * # It has to end, whatever happens to this process
 *
 * ```
 *   store: {id, until, priority, others, ringer?, legacy?}   one session, on disk
 *
 *   start ─────────────▶ save, arm an alarm for `until`
 *   alarm at `until` ──▶ DoNotDisturbReceiver ─▶ end
 *   a scheduled notification due ─▶ [endIfDue] first, then the post
 *   boot, update, launch ─▶ [rearm]: past ─▶ end;  still to come ─▶ on, alarm again
 *   "stop" from Go ────▶ end, if the id is this session's
 * ```
 *
 * [endIfDue] is there for the order of two alarms set for the same moment. A
 * timer's notification and the end of its Do Not Disturb are both due when it
 * is done, AlarmManager promises nothing about which comes first, and a banner
 * posted a moment too early is posted silently.
 *
 * A force stop cancels the alarm and tells no one. The rule then stays on until
 * the app is next opened ([attach] re-arms) or the user switches it off.
 *
 * Everything here runs on the main thread: commands through SystemEvents'
 * funnel, and both receivers.
 */
object DoNotDisturb {
    private const val TAG = "GrMobDoNotDisturb"

    /** Its own file, like the scheduled-notification store's. */
    private const val STORE_NAME = "grmob-do-not-disturb"
    private const val SESSION_KEY = "session"

    private const val VIBRATE = "vibrate"

    private const val OFF_WAIT_MS = 300L
    private const val OFF_STEP_MS = 10L

    private var appContext: Context? = null

    fun attach(context: Context) {
        val app = context.applicationContext
        appContext = app
        // A force stop cancelled the alarm without telling anyone.
        rearm(app)
    }

    fun handle(data: JSONObject) {
        val context = appContext ?: return
        val id = data.optString("id")
        if (id.isEmpty()) return
        when (data.optString("command")) {
            "start" -> start(
                context, id, data.optLong("until", 0L),
                data.optString("priority"), data.optString("others"),
            )
            // Only the session's own id ends it; see core.StopDoNotDisturb.
            "stop" -> if (session(context)?.optString("id") == id) end(context, "stopped")
        }
    }

    /**
     * Whether this build may ask at all, and whether the user has said yes:
     * permission.DoNotDisturb, answered for Permissions.kt by the same object
     * that acts on it so the two cannot disagree.
     */
    internal fun accessStatus(context: Context): String = when {
        !Permissions.declared(context, arrayOf(Manifest.permission.ACCESS_NOTIFICATION_POLICY)) -> "unavailable"
        manager(context)?.isNotificationPolicyAccessGranted == true -> "granted"
        else -> "denied"
    }

    private fun manager(context: Context): NotificationManager? =
        context.getSystemService(NotificationManager::class.java)

    private fun store(context: Context) =
        context.applicationContext.getSharedPreferences(STORE_NAME, Context.MODE_PRIVATE)

    private fun session(context: Context): JSONObject? {
        val raw = store(context).getString(SESSION_KEY, null) ?: return null
        return try {
            JSONObject(raw)
        } catch (e: org.json.JSONException) {
            Log.w(TAG, "dropping an unreadable session", e)
            null
        }
    }

    /**
     * Writes the session. commit() rather than apply(): each write comes just
     * before a change to the phone that only this record knows how to undo, and
     * a process killed between the two must not have lost it.
     */
    private fun save(context: Context, session: JSONObject) {
        store(context).edit().putString(SESSION_KEY, session.toString()).commit()
    }

    /**
     * Starts a session, or changes the one that is on. A session already here
     * is taken over whatever its id: the phone has one, and what it recorded
     * about the phone before (the ringer, the legacy policy) is still what has
     * to be put back.
     */
    private fun start(context: Context, id: String, until: Long, priority: String, others: String) {
        if (until <= System.currentTimeMillis()) return
        if (accessStatus(context) != "granted") {
            Log.w(TAG, "no Do Not Disturb access; not started")
            return
        }
        val current = session(context)
        val session = (current ?: JSONObject())
            .put("id", id).put("until", until).put("priority", priority).put("others", others)
        try {
            // The ringer first, and once: see "The order of the two switches".
            if (current == null) quietRinger(context, session)
            save(context, session)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) setRule(context, session) else legacyOn(context, session)
        } catch (e: SecurityException) {
            // Access revoked between the check above and here. The system has
            // removed the rule itself; the rest is put back as usual.
            Log.w(TAG, "Do Not Disturb refused", e)
            end(context, "refused")
            return
        }
        arm(context, until)
        // One line per change: the log is the only place a person can see why
        // a phone went quiet.
        Log.i(TAG, "on for $id until $until, priority=$priority others=$others")
    }

    /**
     * Ends the session and puts back what it changed. Safe to call when there
     * is none.
     */
    private fun end(context: Context, why: String) {
        val session = session(context) ?: return
        disarm(context)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) removeRules(context) else legacyOff(context, session)
        returnRinger(context, session)
        store(context).edit().remove(SESSION_KEY).commit()
        Log.i(TAG, "off for ${session.optString("id")}: $why")
    }

    /** Ends a session whose time has come; see "It has to end". */
    internal fun endIfDue(context: Context) {
        val until = session(context)?.optLong("until", 0L) ?: return
        if (until <= System.currentTimeMillis()) end(context, "time is up")
    }

    /**
     * Picks a session up after something that clears AlarmManager: ends it if
     * its time passed meanwhile, and otherwise switches it on again (which
     * changes nothing if it still is) and sets its alarm.
     */
    internal fun rearm(context: Context) {
        endIfDue(context)
        val session = session(context) ?: return
        start(
            context, session.optString("id"), session.optLong("until"),
            session.optString("priority"), session.optString("others"),
        )
        // start refuses without access, and a session it refused would sit in
        // the store with the ringer still changed.
        if (accessStatus(context) != "granted") end(context, "access was withdrawn")
    }

    // ── The ringer ──────────────────────────────────────────────────────────

    /** When our rule last went off, on [SystemClock.uptimeMillis]; see [settle]. */
    private var offAt = -OFF_WAIT_MS

    /**
     * Waits for the ringer to be readable again after our rule goes off.
     *
     * The call that takes the rule away returns before the system has caught
     * up, and it catches up in two steps: first the filter reads as off, then,
     * a couple of milliseconds later (measured on API 36; older releases do it
     * all on a thread of their own), the ringer stops reading silent. Between
     * the two, "silent" is a mask and not the ringer. Reading it there loses
     * the user's setting either way round: [returnRinger] takes it for a change
     * someone made and leaves the phone on vibrate, and [quietRinger], in a
     * session started as the last one ended, takes a loud phone for a silent one.
     *
     * On the main thread, and normally a step or two. The whole [OFF_WAIT_MS]
     * is spent only when silent turns out to be the truth, or the user's own Do
     * Not Disturb is on as well; and nothing at all unless our rule went off
     * within that long.
     */
    private fun settle(context: Context, audio: AudioManager) {
        val manager = manager(context) ?: return
        while (SystemClock.uptimeMillis() < offAt + OFF_WAIT_MS &&
            (manager.currentInterruptionFilter != NotificationManager.INTERRUPTION_FILTER_ALL ||
                audio.ringerMode == AudioManager.RINGER_MODE_SILENT)
        ) {
            SystemClock.sleep(OFF_STEP_MS)
        }
    }

    /**
     * Puts a loud ringer on vibrate and notes that it was loud, as "ringer".
     * For a new session only: the ringer cannot be read once our rule is on,
     * and a change the user makes while it is on is theirs to keep.
     */
    private fun quietRinger(context: Context, session: JSONObject) {
        val audio = context.getSystemService(AudioManager::class.java) ?: return
        settle(context, audio)
        if (manager(context)?.currentInterruptionFilter != NotificationManager.INTERRUPTION_FILTER_ALL) return
        if (audio.ringerMode != AudioManager.RINGER_MODE_NORMAL) return
        save(context, session.put("ringer", true))
        audio.ringerMode = AudioManager.RINGER_MODE_VIBRATE
    }

    /** Undoes [quietRinger], unless the ringer has been changed since. Our own rule must be off. */
    private fun returnRinger(context: Context, session: JSONObject) {
        if (!session.has("ringer")) return
        val audio = context.getSystemService(AudioManager::class.java) ?: return
        settle(context, audio)
        // With the user's own Do Not Disturb on this reads silent, so theirs
        // is not switched off by the write.
        if (audio.ringerMode != AudioManager.RINGER_MODE_VIBRATE) return
        audio.ringerMode = AudioManager.RINGER_MODE_NORMAL
    }

    // ── API 29+: a rule of the app's own ────────────────────────────────────

    /** The id every rule of ours carries, which is how [removeRules] knows them. */
    private fun conditionId(context: Context): Uri =
        Condition.newId(context).appendPath("grmob-do-not-disturb").build()

    @RequiresApi(Build.VERSION_CODES.Q)
    private fun setRule(context: Context, session: JSONObject) {
        val manager = manager(context) ?: return
        val condition = conditionId(context)
        val name = context.applicationInfo.loadLabel(context.packageManager).toString()
        val existing = manager.automaticZenRules.entries.firstOrNull { it.value.conditionId == condition }?.key
        val rule = AutomaticZenRule(
            name,
            null,
            // A rule needs a component to stand for it: a condition provider
            // service, or the activity Settings opens for it. This is the one
            // the app has.
            ComponentName(context, MainActivity::class.java),
            condition,
            policy(session),
            NotificationManager.INTERRUPTION_FILTER_PRIORITY,
            true,
        )
        val id = if (existing != null) {
            manager.updateAutomaticZenRule(existing, rule)
            existing
        } else {
            manager.addAutomaticZenRule(rule)
        }
        // Already on, for a session that is being changed. And ignored by the
        // system if the user switched this rule off by hand, which is what
        // keeps an extended timer from overruling them.
        manager.setAutomaticZenRuleState(id, Condition(condition, name, Condition.STATE_TRUE))
    }

    /** The table in the class doc, as a policy. A category left out follows the user's own setting. */
    @RequiresApi(Build.VERSION_CODES.Q)
    private fun policy(session: JSONObject): ZenPolicy {
        val everybody = session.optString("others") == VIBRATE
        val starred = session.optString("priority") == VIBRATE
        val people = when {
            everybody -> ZenPolicy.PEOPLE_TYPE_ANYONE
            starred -> ZenPolicy.PEOPLE_TYPE_STARRED
            else -> ZenPolicy.PEOPLE_TYPE_NONE
        }
        val builder = ZenPolicy.Builder()
            .allowCalls(people)
            .allowMessages(people)
            .allowAlarms(true)
            .allowMedia(true)
            .allowSystem(false)
            .allowReminders(false)
            .allowEvents(false)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            builder.allowConversations(
                when {
                    everybody -> ZenPolicy.CONVERSATION_SENDERS_ANYONE
                    starred -> ZenPolicy.CONVERSATION_SENDERS_IMPORTANT
                    else -> ZenPolicy.CONVERSATION_SENDERS_NONE
                },
            )
        }
        return builder.build()
    }

    /**
     * Removes the app's rule. Found by its condition id rather than by an id
     * saved at creation, so one added by a process that died before it could
     * write anything down is found too.
     */
    @RequiresApi(Build.VERSION_CODES.Q)
    private fun removeRules(context: Context) {
        val manager = manager(context) ?: return
        try {
            val condition = conditionId(context)
            for ((id, rule) in manager.automaticZenRules) {
                if (rule.conditionId == condition) manager.removeAutomaticZenRule(id)
            }
            offAt = SystemClock.uptimeMillis()
        } catch (e: SecurityException) {
            // Access was revoked, and the system removed the rule with it.
            Log.w(TAG, "no access to remove the rule; the system has", e)
        }
    }

    // ── API 24–28: the global filter ────────────────────────────────────────

    /**
     * Sets the phone's one policy and filter, keeping the ones it had in the
     * session as "legacy". If Do Not Disturb was already on it is the user's,
     * and nothing here may loosen it, so it is left as it is.
     */
    private fun legacyOn(context: Context, session: JSONObject) {
        val manager = manager(context) ?: return
        if (!session.has("legacy")) {
            if (manager.currentInterruptionFilter != NotificationManager.INTERRUPTION_FILTER_ALL) {
                Log.i(TAG, "Do Not Disturb is already on; leaving it alone")
                return
            }
            val was = manager.notificationPolicy
            session.put(
                "legacy",
                JSONObject()
                    .put("categories", was.priorityCategories)
                    .put("calls", was.priorityCallSenders)
                    .put("messages", was.priorityMessageSenders)
                    .put("effects", was.suppressedVisualEffects),
            )
            save(context, session)
        } else if (manager.currentInterruptionFilter == NotificationManager.INTERRUPTION_FILTER_ALL) {
            // On before and off now: the user switched it off by hand, and
            // changing the session does not overrule them.
            return
        }
        val was = session.getJSONObject("legacy")
        val everybody = session.optString("others") == VIBRATE
        var categories = was.getInt("categories") and NotificationManager.Policy.PRIORITY_CATEGORY_REPEAT_CALLERS
        if (everybody || session.optString("priority") == VIBRATE) {
            categories = categories or NotificationManager.Policy.PRIORITY_CATEGORY_CALLS or
                NotificationManager.Policy.PRIORITY_CATEGORY_MESSAGES
        }
        // Categories from 28; before it a priority filter always let both by.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            categories = categories or NotificationManager.Policy.PRIORITY_CATEGORY_ALARMS or
                NotificationManager.Policy.PRIORITY_CATEGORY_MEDIA
        }
        val people = if (everybody) {
            NotificationManager.Policy.PRIORITY_SENDERS_ANY
        } else {
            NotificationManager.Policy.PRIORITY_SENDERS_STARRED
        }
        manager.notificationPolicy =
            NotificationManager.Policy(categories, people, people, was.getInt("effects"))
        manager.setInterruptionFilter(NotificationManager.INTERRUPTION_FILTER_PRIORITY)
    }

    /** Undoes [legacyOn]: the filter off unless someone has changed it since, and the old policy back. */
    private fun legacyOff(context: Context, session: JSONObject) {
        val was = session.optJSONObject("legacy") ?: return
        session.remove("legacy")
        val manager = manager(context) ?: return
        try {
            if (manager.currentInterruptionFilter == NotificationManager.INTERRUPTION_FILTER_PRIORITY) {
                manager.setInterruptionFilter(NotificationManager.INTERRUPTION_FILTER_ALL)
                offAt = SystemClock.uptimeMillis()
            }
            manager.notificationPolicy = NotificationManager.Policy(
                was.getInt("categories"), was.getInt("calls"), was.getInt("messages"), was.getInt("effects"),
            )
        } catch (e: SecurityException) {
            Log.w(TAG, "no access to put the policy back", e)
        }
    }

    // ── The alarm that ends it ──────────────────────────────────────────────

    private fun alarms(context: Context): AlarmManager? = context.getSystemService(AlarmManager::class.java)

    /**
     * One session, so one PendingIntent for each kind of alarm [arm] sets, told
     * apart by [request]: arming again moves the alarm.
     */
    private fun endIntent(context: Context, request: Int): PendingIntent = PendingIntent.getBroadcast(
        context,
        request,
        Intent(context, DoNotDisturbReceiver::class.java),
        PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
    )

    private const val MAIN_ALARM = 0
    private const val WINDOW_ALARM = 1

    /** The narrowest window Android 12+ gives an app without exact alarms; asking for less gets this. */
    private const val WINDOW_MS = 10 * 60 * 1000L

    /**
     * Sets the alarm that ends the session: to the moment where the app may,
     * and otherwise two inexact ones, the first of which ends it. Neither is
     * enough alone:
     *
     *   setAndAllowWhileIdle   fires in Doze, but its window is three quarters
     *                          of the time left: 19 minutes for a 25-minute
     *                          timer (measured, API 36)
     *   setWindow              10 minutes at most, but Doze holds it back
     *
     * While the app runs, Go ends the session on time either way.
     */
    private fun arm(context: Context, until: Long) {
        val alarms = alarms(context) ?: return
        disarm(context)
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S || alarms.canScheduleExactAlarms()) {
            try {
                alarms.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, until, endIntent(context, MAIN_ALARM))
                return
            } catch (e: SecurityException) {
                Log.w(TAG, "exact alarms revoked just now; using inexact ones", e)
            }
        }
        alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, until, endIntent(context, MAIN_ALARM))
        alarms.setWindow(AlarmManager.RTC_WAKEUP, until, WINDOW_MS, endIntent(context, WINDOW_ALARM))
    }

    private fun disarm(context: Context) {
        val alarms = alarms(context) ?: return
        alarms.cancel(endIntent(context, MAIN_ALARM))
        alarms.cancel(endIntent(context, WINDOW_ALARM))
    }
}

/**
 * The alarm at the end of a session; see "It has to end" on [DoNotDisturb]. A
 * manifest receiver, so the system can start the app's process to deliver it.
 * Not exported: only this app's own PendingIntent reaches it.
 */
class DoNotDisturbReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        DoNotDisturb.endIfDue(context.applicationContext)
    }
}
