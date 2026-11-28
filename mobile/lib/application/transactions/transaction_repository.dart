import '../../domain/transactions/transaction.dart';

/// Persistência de transações consumida pelos services do módulo.
///
/// A implementação fica em `infra/transactions/` e é ligada a esta interface
/// pelos providers do Riverpod.
abstract class TransactionRepository {
  /// Stream com o histórico completo, da transação mais recente para a mais
  /// antiga, atualizado a cada mudança no banco local.
  Stream<List<Transaction>> watchAll();

  /// Grava uma transação confirmada no banco local.
  Future<void> save(Transaction transaction);
}
