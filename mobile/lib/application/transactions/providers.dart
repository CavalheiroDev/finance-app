import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../domain/transactions/transaction.dart';
import '../../infra/transactions/providers.dart';
import 'transaction_service.dart';

/// Service de transações injetado nas telas. As interfaces de persistência
/// ficam no módulo de application e as implementações em infra.
final transactionServiceProvider = Provider<TransactionService>((ref) {
  return TransactionService(ref.watch(transactionRepositoryProvider));
});

/// Histórico local observado pela tela inicial.
final historyProvider = StreamProvider<List<Transaction>>((ref) {
  return ref.watch(transactionServiceProvider).watchHistory();
});
