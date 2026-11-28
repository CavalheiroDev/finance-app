import 'package:drift/drift.dart';

import '../../application/transactions/transaction_repository.dart';
import '../../domain/transactions/transaction.dart';
import '../database/app_database.dart';

/// Implementação do repositório de transações sobre o Drift.
class DriftTransactionRepository implements TransactionRepository {
  DriftTransactionRepository(this._db);

  final AppDatabase _db;

  @override
  Stream<List<Transaction>> watchAll() {
    final query = _db.select(_db.transactionRecords)
      ..orderBy([
        (t) => OrderingTerm.desc(t.occurredAt),
        (t) => OrderingTerm.desc(t.createdAt),
      ]);

    return query.watch().map(_toTransactions);
  }

  @override
  Future<void> save(Transaction transaction) {
    return _db
        .into(_db.transactionRecords)
        .insert(
          TransactionRecordsCompanion.insert(
            id: transaction.id,
            amountCents: transaction.amountCents,
            type: transaction.type.name,
            description: transaction.description,
            occurredAt: transaction.occurredAt,
          ),
          mode: InsertMode.insertOrIgnore,
        );
  }

  List<Transaction> _toTransactions(List<TransactionRecord> rows) {
    return rows
        .map(
          (row) => Transaction(
            id: row.id,
            amountCents: row.amountCents,
            type:
                TransactionType.values.asNameMap()[row.type] ??
                TransactionType.expense,
            description: row.description,
            occurredAt: row.occurredAt,
          ),
        )
        .toList();
  }
}
