package com.cavalheirodev.finance

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.cavalheirodev.finance.storage.TransactionEntity
import com.cavalheirodev.finance.ui.TransactionsScreen

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        val database = (application as FinanceApplication).database
        val transactions = database.transactionDao().observeAll()
        setContent {
            val entries: List<TransactionEntity>? by transactions.collectAsStateWithLifecycle(
                initialValue = null,
            )
            MaterialTheme(
                colorScheme = if (isSystemInDarkTheme()) darkColorScheme() else lightColorScheme(),
            ) {
                TransactionsScreen(entries)
            }
        }
    }
}
