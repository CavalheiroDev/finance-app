# App Flutter de finanças

O app usa Flutter 3.50 (Dart 3.14) com Riverpod, Drift e Material 3. A tela inicial observa o histórico local de transações e mostra o estado vazio quando o banco acaba de ser criado. Os valores são guardados em centavos e o identificador de cada transação é um UUID gerado no aparelho. O cadastro de transações está na terceira iteração do [plano](../PLANO-DESENVOLVIMENTO.md).

## Stack

A lista completa de pacotes e versões está na [visão geral das features](../features/visao-geral.md#versões-do-app-conferidas-no-pub-dev-em-28112026). As decisões principais: Riverpod para estado e injeção de dependências, Drift como banco local (equivalente ao Room), `material_ui` para a interface.

## Requisitos

- Flutter 3.50.1 stable (Dart 3.14)
- JDK 17 ou superior (usamos o Temurin 21)
- Android SDK Platform 36 e Build-Tools 36.0.0

Configure `JAVA_HOME` e `ANDROID_HOME` para apontar para as instalações locais. O Gradle Wrapper baixa a distribuição Gradle 9.5 declarada em [android/gradle/wrapper](android/gradle/wrapper/gradle-wrapper.properties).

## Executar

```bash
flutter pub get
dart run build_runner build --delete-conflicting-outputs
flutter run
```

Com um aparelho Android conectado pelo ADB (ou um emulador), `flutter run` instala e abre o app.

## Testes

```bash
flutter test
```

- [test/database_persistence_test.dart](test/database_persistence_test.dart) valida que um lançamento é recuperado após fechar e reabrir o banco local, que o histórico ordena do mais recente para o mais antigo e que regravar a mesma transação não duplica o lançamento.
- [test/history_screen_test.dart](test/history_screen_test.dart) valida o estado vazio e a exibição de um lançamento com valor em reais.

## Compilar

```bash
flutter build apk --debug
```

O APK fica em `build/app/outputs/flutter-apk/app-debug.apk`.

## Código gerado

As tabelas ficam em [lib/infra/database/app_database.dart](lib/infra/database/app_database.dart). Depois de alterar uma tabela ou consulta, gere o código do Drift e inclua a saída no mesmo commit:

```bash
dart run build_runner build --delete-conflicting-outputs
```

O [workflow Flutter](../.github/workflows/flutter.yml) valida formatação, análise estática, código gerado, testes com cobertura e a compilação do APK.
