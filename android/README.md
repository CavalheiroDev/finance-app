# App Android de finanças

O app usa Kotlin, Jetpack Compose e Room. A tela inicial apresenta o histórico local de transações e mostra o estado vazio quando o banco acaba de ser criado. O Room guarda os valores em centavos e exporta o schema versionado em [app/schemas](app/schemas/). O cadastro de transações está na terceira iteração do [plano](../PLANO-DESENVOLVIMENTO.md).

## Compilar

Na pasta `android`, use JDK 17, Android SDK Platform 36 e Build Tools 35.0.0. Configure `JAVA_HOME` e `ANDROID_HOME` para apontar para as instalações locais, ou abra a pasta no Android Studio com esses componentes instalados. O Gradle Wrapper baixa a distribuição Gradle verificada pelo checksum do projeto.

```sh
./gradlew :app:assembleDebug :app:lintDebug
```

O APK de debug fica em `app/build/outputs/apk/debug/app-debug.apk`.

## Rodar no aparelho ou emulador

Com um aparelho Android 5.0 ou superior conectado pelo ADB, execute:

```sh
./gradlew :app:installDebug
./gradlew :app:connectedDebugAndroidTest
```

Abra **Finanças** e confira a tela de transações. O teste de instrumentação grava um lançamento em um banco de teste, fecha o banco e confirma o mesmo registro após reabri-lo.

O [workflow Android](../.github/workflows/android.yml) valida o Gradle Wrapper, o build, o lint e o schema do Room. Também compila o APK de instrumentação para execução em um aparelho ou emulador.
