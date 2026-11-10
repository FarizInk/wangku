package id.wangku.app

import android.app.Application

/** Application graph root — manual DI (no framework; see plan architecture). */
class WangkuApp : Application() {
    override fun onCreate() {
        super.onCreate()
    }
}
