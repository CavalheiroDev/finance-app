package com.cavalheirodev.finance.storage

import android.content.Context
import androidx.room.Room
import androidx.test.core.app.ApplicationProvider
import androidx.test.ext.junit.runners.AndroidJUnit4
import java.util.UUID
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class FinanceDatabaseTest {
    @Test
    fun transactionSurvivesReopeningTheDatabase() = runBlocking {
        val context = ApplicationProvider.getApplicationContext<Context>()
        val name = "finance-test-${UUID.randomUUID()}.db"
        val transaction = TransactionEntity(
            id = UUID.randomUUID().toString(),
            description = "Despesa de teste",
            amountCents = 1_259L,
            occurredAtMillis = 1_700_000_000_000L,
        )

        try {
            val database = Room.databaseBuilder(context, FinanceDatabase::class.java, name).build()
            try {
                database.transactionDao().insert(transaction)
            } finally {
                database.close()
            }

            val reopened = Room.databaseBuilder(context, FinanceDatabase::class.java, name).build()
            try {
                assertEquals(listOf(transaction), reopened.transactionDao().observeAll().first())
            } finally {
                reopened.close()
            }
        } finally {
            context.deleteDatabase(name)
        }
    }
}
