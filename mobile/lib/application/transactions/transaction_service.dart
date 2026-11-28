import '../../domain/transactions/transaction.dart';
import 'transaction_repository.dart';

/// Casos de uso de transações: o app mostra o histórico e grava lançamentos
/// confirmados no banco local. A sincronização com a API entra nas próximas
/// iterações e consome os mesmos métodos.
class TransactionService {
  TransactionService(this._repository);

  final TransactionRepository _repository;

  /// Histórico local, da transação mais recente para a mais antiga.
  Stream<List<Transaction>> watchHistory() => _repository.watchAll();

  /// Grava uma transação confirmada no banco local.
  Future<void> save(Transaction transaction) => _repository.save(transaction);
}
