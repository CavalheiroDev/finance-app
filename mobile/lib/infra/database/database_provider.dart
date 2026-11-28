import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'app_database.dart';

/// Banco local compartilhado. Os testes substituem este provider por um
/// banco em memória ou em arquivo temporário.
final databaseProvider = Provider<AppDatabase>((ref) {
  final db = AppDatabase();
  ref.onDispose(db.close);
  return db;
});
