/// Tipo de uma transação confirmada. O valor em centavos é sempre positivo;
/// o tipo é que distingue entrada de saída, conforme a spec do MVP.
enum TransactionType { expense, income }

/// Transação confirmada e gravada no banco local.
class Transaction {
  const Transaction({
    required this.id,
    required this.amountCents,
    required this.type,
    required this.description,
    required this.occurredAt,
  });

  /// UUID gerado no aparelho.
  final String id;

  /// Valor em centavos, sempre positivo.
  final int amountCents;

  final TransactionType type;

  final String description;

  /// Data em que a transação ocorreu.
  final DateTime occurredAt;
}
