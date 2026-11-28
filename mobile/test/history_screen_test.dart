import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:financas/application/transactions/transaction_repository.dart';
import 'package:financas/domain/transactions/transaction.dart';
import 'package:financas/infra/transactions/providers.dart';
import 'package:financas/presentation/app.dart';

/// Repositório de teste: o histórico já vem pronto, sem banco de dados.
///
/// A persistência real do Drift é coberta por
/// [database_persistence_test.dart]. Aqui o objetivo é validar a tela.
class _FakeRepository implements TransactionRepository {
  _FakeRepository(this.transactions);

  final List<Transaction> transactions;

  @override
  Stream<List<Transaction>> watchAll() => Stream.value(transactions);

  @override
  Future<void> save(Transaction transaction) async {}
}

void main() {
  Future<void> pumpApp(WidgetTester tester, List<Transaction> transactions) {
    return tester.pumpWidget(
      ProviderScope(
        overrides: [
          transactionRepositoryProvider.overrideWithValue(
            _FakeRepository(transactions),
          ),
        ],
        child: const FinancasApp(),
      ),
    );
  }

  testWidgets('mostra o estado vazio quando o histórico está sem lançamentos', (
    tester,
  ) async {
    await pumpApp(tester, []);
    await tester.pumpAndSettle();

    expect(find.text('Finanças'), findsOneWidget);
    expect(find.text('Nenhuma transação por aqui'), findsOneWidget);
  });

  testWidgets('mostra um lançamento com valor em reais', (tester) async {
    await pumpApp(tester, [
      Transaction(
        id: '8535bce0-bd9c-4e15-84be-1babe46b8dd2',
        amountCents: 5000,
        type: TransactionType.expense,
        description: 'Compra no mercado',
        occurredAt: DateTime(2026, 11, 28, 10, 30),
      ),
    ]);
    await tester.pumpAndSettle();

    expect(find.text('Compra no mercado'), findsOneWidget);
    // O intl usa um espaço inseparável (U+00A0) entre o símbolo e o valor.
    expect(find.text('-R\$\u00A050,00'), findsOneWidget);
    expect(find.text('28/11/2026 10:30'), findsOneWidget);
    expect(find.text('Nenhuma transação por aqui'), findsNothing);
  });
}
