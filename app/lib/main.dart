import 'package:flutter/material.dart';

void main() => runApp(const RasalokaApp());

class RasalokaApp extends StatelessWidget {
  const RasalokaApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Rasaloka',
      theme: ThemeData(colorSchemeSeed: Colors.orange, useMaterial3: true),
      home: const Scaffold(body: Center(child: Text('Rasaloka'))),
    );
  }
}
