import 'package:drift/drift.dart';
import 'package:drift_flutter/drift_flutter.dart';

part 'app_database.g.dart';

/// Tabela local de transações confirmadas.
///
/// O identificador é um UUID gerado no aparelho e os valores monetários são
/// inteiros em centavos, conforme a spec do MVP. O tipo distingue entrada de
/// saída; o valor em si é sempre positivo.
class TransactionRecords extends Table {
  /// UUID gerado no aparelho.
  TextColumn get id => text()();

  /// Valor da transação em centavos, sempre positivo.
  IntColumn get amountCents => integer()();

  /// 'expense' ou 'income'.
  TextColumn get type => text()();

  TextColumn get description => text()();

  /// Data em que a transação ocorreu.
  DateTimeColumn get occurredAt => dateTime()();

  DateTimeColumn get createdAt => dateTime().withDefault(currentDateAndTime)();

  @override
  Set<Column> get primaryKey => {id};
}

@DriftDatabase(tables: [TransactionRecords])
class AppDatabase extends _$AppDatabase {
  /// Banco usado pelo app. O arquivo fica no diretório de documentos.
  AppDatabase() : super(_openConnection());

  /// Executor explícito, usado nos testes com banco em memória ou em arquivo.
  AppDatabase.test(super.executor);

  @override
  int get schemaVersion => 1;

  @override
  MigrationStrategy get migration =>
      MigrationStrategy(onCreate: (m) => m.createAll());
}

QueryExecutor _openConnection() {
  return driftDatabase(name: 'financas');
}
