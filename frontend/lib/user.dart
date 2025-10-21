import 'dart:convert';
import 'dart:developer';
import 'package:full_stack_absent/error_handling.dart';
import 'package:full_stack_absent/main.dart';
import 'package:http/http.dart' as http;
import 'package:flutter/material.dart';

class User {
  final int id;
  final String username;
  final String email;
  User({required this.id, required this.username, required this.email});
  factory User.fromJson(Map<String, dynamic> json) {
    return User(
      id: json['id'],
      username: json['username'],
      email: json['email'],
    );
  }
  static Future<List<User>> fetchUsers(String uri) async {
    final response = await http.get(Uri.parse(uri));
    if (response.statusCode == 200) {
      final Map<String, dynamic> jsonBody = json.decode(response.body);
      final List<dynamic> data = jsonBody['users'];
      return data.map((json) => User.fromJson(json)).toList();
    } else {
      throw Exception('Failed to load users');
    }
  }

  static Future<Result<User>> login(
    String uri,
    String username,
    String password,
  ) async {
    final response = await http.post(
      Uri.parse(uri),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({'username': username, 'password': password}),
    );

    if (response.statusCode == 200) {
      final data = json.decode(response.body);
      return Ok(User.fromJson(data));
    } else {
      final data = jsonDecode(response.body);
      return Err('${data['error']}');
    }
  }

  static Future<Result<User>> register(
    String uri,
    String name,
    String email,
    String password,
  ) async {
    final response = await http.post(
      Uri.parse(uri),
      headers: {'Content-Type': 'application/json'},
      body: json.encode({
        'username': name,
        'email': email,
        'password': password,
      }),
    );

    if (response.statusCode == 200 || response.statusCode == 201) {
      final data = json.decode(response.body);
      return Ok(User.fromJson(data));
    } else {
      final data = jsonDecode(response.body);
      return Err('${data['error']}');
    }
  }
}

class UserListWidget extends StatefulWidget {
  final String apiUri;
  const UserListWidget({super.key, required this.apiUri});

  @override
  State<UserListWidget> createState() => _UserListWidgetState();
}

class _UserListWidgetState extends State<UserListWidget> {
  late Future<List<User>> _futureUsers;

  @override
  void initState() {
    super.initState();
    _futureUsers = User.fetchUsers(widget.apiUri);
  }

  void getUsers() {
    setState(() {
      _futureUsers = User.fetchUsers(widget.apiUri);
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<List<User>>(
      future: _futureUsers,
      builder: (context, snapshot) {
        if (snapshot.connectionState == ConnectionState.waiting) {
          return Row(
            children: [
              const CircularProgressIndicator(),
              const SizedBox(width: 12),
              Text('Loading from ${widget.apiUri}'),
            ],
          );
        } else if (snapshot.hasError) {
          debugPrint('Error: ${snapshot.error}');
          return Center(child: Text('Error: ${snapshot.error}'));
        } else if (!snapshot.hasData || snapshot.data!.isEmpty) {
          return const Center(child: Text('No users found.'));
        }
        final users = snapshot.data!;

        return Column(
          children: [
            Expanded(
              child: ListView.builder(
                itemCount: users.length,
                itemBuilder: (context, index) {
                  final user = users[index];
                  return ListTile(
                    title: Text(user.username),
                    subtitle: Text('ID: ${user.id}'),
                  );
                },
              ),
            ),
          ],
        );
      },
    );
  }
}
