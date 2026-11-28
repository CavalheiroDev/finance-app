import 'package:material_ui/material_ui.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import 'history/history_screen.dart';

/// Rotas do app. Cada tela nova ganha sua rota aqui.
final routerProvider = Provider<GoRouter>((ref) {
  return GoRouter(
    routes: [
      GoRoute(path: '/', builder: (context, state) => const HistoryScreen()),
    ],
  );
});

/// Raiz do app.
class FinancasApp extends ConsumerWidget {
  const FinancasApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return MaterialApp.router(
      title: 'Finanças',
      onGenerateTitle: (context) => 'Finanças',
      routerConfig: ref.watch(routerProvider),
    );
  }
}
