package com.miles.weatheralerts

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            WeatherAlertScreen()
        }
    }
}

@Composable
fun WeatherAlertScreen() {
    val location = remember { mutableStateOf("Denver") }
    val maxTemp = remember { mutableStateOf("95") }
    val maxWind = remember { mutableStateOf("40") }

    MaterialTheme {
        Surface {
            Column(modifier = Modifier.padding(20.dp)) {
                Text("Weather Alerts", style = MaterialTheme.typography.headlineMedium)
                Spacer(modifier = Modifier.height(16.dp))
                OutlinedTextField(
                    value = location.value,
                    onValueChange = { location.value = it },
                    label = { Text("Location") },
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = maxTemp.value,
                    onValueChange = { maxTemp.value = it },
                    label = { Text("Max temperature") },
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = maxWind.value,
                    onValueChange = { maxWind.value = it },
                    label = { Text("Max wind mph") },
                    modifier = Modifier.fillMaxWidth()
                )
                Spacer(modifier = Modifier.height(16.dp))
                Text("Backend endpoint: POST /evaluate")
            }
        }
    }
}
