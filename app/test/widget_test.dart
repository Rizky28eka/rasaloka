import 'package:flutter_test/flutter_test.dart';
import 'package:rasaloka_app/main.dart';

void main() {
  testWidgets('menampilkan nama aplikasi', (tester) async {
    await tester.pumpWidget(const RasalokaApp());
    expect(find.text('Rasaloka'), findsOneWidget);
  });
}
