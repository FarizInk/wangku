package id.wangku.app.compat

/**
 * The oldest server this app works with. Raise it (and VERSION's minor) when the
 * app starts using server API that older servers don't have: CLAUDE.md "Versioning".
 */
const val MIN_SERVER = "1.1.0"

/** What a server said on /api/version, remembered per address. */
sealed interface ServerAnswer {
    /** Never reached: nothing to go by. */
    data object Unknown : ServerAnswer

    /** It answers, but has no /api/version: older than 1.1.0. */
    data object Missing : ServerAnswer

    data class Known(val version: String, val minAndroid: String, val apkUrl: String) : ServerAnswer
}

/** Whether this app and its server work together. */
sealed interface Compat {
    data object Ok : Compat

    /** The server was released with a newer app. A banner, nothing forced. */
    data class UpdateAvailable(val version: String, val apkUrl: String) : Compat

    /** The server no longer works with this app. Locked until updated. */
    data class AppTooOld(val minAndroid: String, val apkUrl: String) : Compat

    /** The app needs a newer server; [serverVersion] is null when it has no /api/version. */
    data class ServerTooOld(val serverVersion: String?) : Compat

    val locked: Boolean get() = this is AppTooOld || this is ServerTooOld
}

/**
 * The rule (spec "App ↔ server version compatibility"). A dev server has no
 * version of its own to compare, so it never nags nor counts as too old; its
 * min_android still holds, because its API refuses older apps all the same.
 */
fun evaluate(app: String, minServer: String, answer: ServerAnswer): Compat {
    val known = when (answer) {
        ServerAnswer.Unknown -> return Compat.Ok
        ServerAnswer.Missing -> return Compat.ServerTooOld(null)
        is ServerAnswer.Known -> answer
    }
    val mine = Semver.parse(app) ?: return Compat.Ok
    val minAndroid = Semver.parse(known.minAndroid)
    if (minAndroid != null && mine < minAndroid) return Compat.AppTooOld(known.minAndroid, known.apkUrl)
    val server = Semver.parse(known.version) ?: return Compat.Ok
    if (server < (Semver.parse(minServer) ?: error("bad MIN_SERVER $minServer"))) return Compat.ServerTooOld(known.version)
    if (server > mine) return Compat.UpdateAvailable(known.version, known.apkUrl)
    return Compat.Ok
}
