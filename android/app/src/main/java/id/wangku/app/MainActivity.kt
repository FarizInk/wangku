package id.wangku.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.material3.Text
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.ui.Modifier
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.theme.WangkuTheme

/** Temporary host — replaced by the navigation scaffold in Task 6. */
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        var dark = false
        setContent {
            WangkuTheme(dark = dark) {
                val galaxy = LocalGalaxy.current
                Surface(modifier = Modifier.fillMaxSize(), color = galaxy.void) {
                    Text("Wangku", style = androidx.compose.material3.MaterialTheme.typography.displayLarge,
                        color = galaxy.ink)
                }
            }
        }
    }
}
