import 'package:flutter_dotenv/flutter_dotenv.dart';

final String ip = dotenv.env['IP_ADDRESS'] ?? 'localhost';
final String apiUrl = 'http://$ip:8080/api';
