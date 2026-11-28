import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../application/transactions/transaction_repository.dart';
import '../database/database_provider.dart';
import 'transaction_repository.dart';

/// Liga a interface de persistência do módulo à implementação do Drift.
final transactionRepositoryProvider = Provider<TransactionRepository>((ref) {
  return DriftTransactionRepository(ref.watch(databaseProvider));
});
