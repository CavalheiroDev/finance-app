package com.cavalheirodev.finance

import android.app.Application
import androidx.room.Room
import com.cavalheirodev.finance.storage.FinanceDatabase

class FinanceApplication : Application() {
    val database: FinanceDatabase by lazy {
        Room.databaseBuilder(this, FinanceDatabase::class.java, "finance.db").build()
    }
}
