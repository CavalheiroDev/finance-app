import 'dart:io';

import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:financas/application/transactions/transaction_service.dart';
import 'package:financas/domain/transactions/transaction.dart';
import 'package:financas/infra/database/app_database.dart';
import 'package:financas/infra/transactions/transaction_repository.dart';

void main() {
  late Directory tempDir;

  setUp(() {
    tempDir = Directory.systemTemp.createTempSync('financas_db_test');
  });

  tearDown(() {
    tempDir.deleteSync(recursive: true);
  });

  AppDatabase openDatabase(String fileName) {
    final file = File('${tempDir.path}/$fileName');
    return AppDatabase.test(NativeDatabase(file));
  }

  test(
    'um lançamento gravado é recuperado após fechar e reabrir o banco',
    () async {
      final db = openDatabase('financas.sqlite');
      final service = TransactionService(DriftTransactionRepository(db));

      await service.save(
        _transaction(
          '8535bce0-bd9c-4e15-84be-1babe46b8dd2',
          DateTime(2026, 11, 28, 10, 30),
          'Compra no mercado',
        ),
      );

      await db.close();

      final reopenedDb = openDatabase('financas.sqlite');
      addTearDown(reopenedDb.close);

      final repository = DriftTransactionRepository(reopenedDb);
      final history = await repository.watchAll().first;

      expect(history, hasLength(1));
      final recovered = history.single;
      expect(recovered.id, '8535bce0-bd9c-4e15-84be-1babe46b8dd2');
      expect(recovered.amountCents, 5000);
      expect(recovered.type, TransactionType.expense);
      expect(recovered.description, 'Compra no mercado');
      expect(recovered.occurredAt, DateTime(2026, 11, 28, 10, 30));
    },
  );

  test(
    'o histórico ordena da transação mais recente para a mais antiga',
    () async {
      final db = openDatabase('ordem.sqlite');
      addTearDown(db.close);

      final repository = DriftTransactionRepository(db);
      final service = TransactionService(repository);

      await service.save(
        _transaction('antiga', DateTime(2026, 11, 1), 'Mercado'),
      );
      await service.save(
        _transaction('recente', DateTime(2026, 11, 28), 'Farmácia'),
      );

      final history = await repository.watchAll().first;

      expect(history.map((t) => t.id).toList(), ['recente', 'antiga']);
    },
  );

  test(
    'gravar duas vezes a mesma transação não duplica o lançamento',
    () async {
      final db = openDatabase('idempotente.sqlite');
      addTearDown(db.close);

      final repository = DriftTransactionRepository(db);
      final service = TransactionService(repository);
      final transaction = _transaction(
        'uuid-1',
        DateTime(2026, 11, 28),
        'Mercado',
      );

      await service.save(transaction);
      await service.save(transaction);

      final history = await repository.watchAll().first;

      expect(history, hasLength(1));
    },
  );
}

Transaction _transaction(String id, DateTime occurredAt, String description) {
  return Transaction(
    id: id,
    amountCents: 5000,
    type: TransactionType.expense,
    description: description,
    occurredAt: occurredAt,
  );
}
