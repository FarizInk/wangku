package id.wangku.app.compat

/** MAJOR.MINOR.PATCH, as the repo's VERSION; anything after "-" or "+" is ignored. */
data class Semver(val major: Int, val minor: Int, val patch: Int) : Comparable<Semver> {

    override fun compareTo(other: Semver): Int =
        compareValuesBy(this, other, Semver::major, Semver::minor, Semver::patch)

    companion object {
        private val CORE = Regex("""(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)""")

        fun parse(text: String): Semver? {
            val core = text.substringBefore('-').substringBefore('+')
            val (major, minor, patch) = CORE.matchEntire(core)?.destructured ?: return null
            return Semver(major.toInt(), minor.toInt(), patch.toInt())
        }
    }
}
