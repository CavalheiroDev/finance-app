import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../application/transactions/providers.dart';
import '../../domain/transactions/transaction.dart';

/// Tela inicial com o histórico local de transações. Os dados vêm do banco
/// local e a sincronização com a API entra nas próximas iterações.
class HistoryScreen extends ConsumerWidget {
  const HistoryScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final history = ref.watch(historyProvider);

    return Scaffold(
      appBar: AppBar(title: const Text('Finanças')),
      body: history.when(
        loading: () => const Center(child: CircularProgressIndicator()),
        error: (error, _) => Center(
          child: Text('Não foi possível carregar o histórico: $error'),
        ),
        data: (transactions) {
          if (transactions.isEmpty) {
            return const _EmptyHistory();
          }
          return ListView.builder(
            itemCount: transactions.length,
            itemBuilder: (context, index) =>
                _TransactionTile(transaction: transactions[index]),
          );
        },
      ),
    );
  }
}

class _EmptyHistory extends StatelessWidget {
  const _EmptyHistory();

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            Icons.receipt_long_outlined,
            size: 64,
            color: Theme.of(context).colorScheme.outline,
          ),
          const SizedBox(height: 16),
          Text(
            'Nenhuma transação por aqui',
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: 8),
          Text(
            'O histórico aparece depois do primeiro lançamento.',
            style: Theme.of(context).textTheme.bodyMedium
                ?.copyWith(color: Theme.of(context).colorScheme.outline),
          ),
        ],
      ),
    );
  }
}

class _TransactionTile extends StatelessWidget {
  const _TransactionTile({required this.transaction});

  final Transaction transaction;

  String get _formattedAmount {
    final signedCents = transaction.type == TransactionType.income
        ? transaction.amountCents
        : -transaction.amountCents;
    return NumberFormat.currency(
      locale: 'pt_BR',
      symbol: 'R\$',
      decimalDigits: 2,
    ).format(signedCents / 100);
  }

  @override
  Widget build(BuildContext context) {
    final isIncome = transaction.type == TransactionType.income;

    return ListTile(
      leading: Icon(
        isIncome ? Icons.trending_up : Icons.trending_down,
        color: isIncome ? Colors.green.shade700 : Colors.red.shade700,
      ),
      title: Text(transaction.description),
      subtitle: Text(
        DateFormat('dd/MM/yyyy HH:mm').format(transaction.occurredAt),
      ),
      trailing: Text(
        _formattedAmount,
        style: TextStyle(
          fontWeight: FontWeight.bold,
          color: isIncome ? Colors.green.shade700 : Colors.red.shade700,
        ),
      ),
    );
  }
}
