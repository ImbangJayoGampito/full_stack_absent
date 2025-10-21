import 'package:flutter/material.dart';
import 'package:full_stack_absent/auth/register.dart';
import 'user.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'auth/login.dart';

import 'package:full_stack_absent/product.dart';
import 'package:full_stack_absent/proxy.dart';

class MainNavigation extends StatefulWidget {
  final User user;
  const MainNavigation({super.key, required this.title, required this.user});

  // This widget is the home page of your application. It is stateful, meaning
  // that it has a State object (defined below) that contains fields that affect
  // how it looks.

  // This class is the configuration for the state. It holds the values (in this
  // case the title) provided by the parent (in this case the App widget) and
  // used by the build method of the State. Fields in a Widget subclass are
  // always marked "final".

  final String title;
  @override
  State<MainNavigation> createState() => _MainNavigationState();
}

class _MainNavigationState extends State<MainNavigation> {
  int _selectedIndex = 0;
  static const TextStyle optionStyle = TextStyle(
    fontSize: 30,
    fontWeight: FontWeight.bold,
  );
  late final List<Widget> widgetOptions;

  @override
  void initState() {
    super.initState();
    widgetOptions = <Widget>[
      HomePage(user: widget.user),
      ProductList(apiUri: "$apiUrl/products"),
      ProfilePage(currentUser: widget.user),
    ];
  }

  void _onItemTapped(int index) {
    setState(() {
      _selectedIndex = index;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        title: Text(widget.title),
      ),
      drawer: Drawer(
        child: ListView(
          padding: EdgeInsets.zero,
          children: [
            DrawerHeader(
              decoration: BoxDecoration(
                color: Theme.of(context).colorScheme.primary,
              ),
              child: Text('Shoppenheimer'),
            ),
            ListTile(
              title: Text('Mock Arithmetic!'),
              onTap: () {
                Navigator.push(
                  context,
                  MaterialPageRoute(builder: (context) => ArithmeticWidget()),
                );
              },
            ),
            ListTile(
              title: Text.rich(
                TextSpan(
                  text: 'Log out',
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.bold,
                    color: Colors.red,
                  ),
                ),
              ),

              onTap: () {
                Navigator.pushReplacement(
                  context,
                  MaterialPageRoute(builder: (context) => LoginPage()),
                );
              },
            ),
            // Add more items as needed
          ],
        ),
      ),

      body: Center(child: widgetOptions.elementAt(_selectedIndex)),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: _selectedIndex,
        onTap: _onItemTapped,
        items: const [
          BottomNavigationBarItem(icon: Icon(Icons.home), label: 'Home'),
          BottomNavigationBarItem(
            icon: Icon(Icons.shopping_cart),
            label: 'Products',
          ),
          BottomNavigationBarItem(icon: Icon(Icons.person), label: 'Profile'),
        ],
      ),
    );
  }
}

class HomePage extends StatefulWidget {
  final User user;
  const HomePage({super.key, required this.user});
  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> {
  @override
  Widget build(BuildContext context) {
    return Center(
      child: Stack(
        children: [
          Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: <Widget>[
              Text('Hello ${widget.user.username} and welcome to my app!'),
            ],
          ),
        ],
      ),
    );
  }
}

class ProfilePage extends StatelessWidget {
  @override
  final User currentUser;

  const ProfilePage({super.key, required this.currentUser});
  Widget build(BuildContext context) {
    return Center(
      child: Column(
        children: [
          CircleAvatar(
            radius: 50,
            backgroundImage: AssetImage('assets/images/profile.png'),
          ),
          SizedBox(height: 16),

          Text(
            'Hello, ${currentUser.username}',
            style: TextStyle(fontSize: 24, fontWeight: FontWeight.bold),
          ),
          SizedBox(height: 24),
          Text(
            'Email: ${currentUser.email}',
            style: TextStyle(fontSize: 16, color: Colors.grey[600]),
          ),
        ],
      ),
    );
  }
}

class ArithmeticWidget extends StatefulWidget {
  @override
  _ArithmeticWidgetState createState() => _ArithmeticWidgetState();
}

class _ArithmeticWidgetState extends State<ArithmeticWidget> {
  int _a = 0;
  int _b = 0;
  String _result = "";

  void _add() {
    setState(() {
      _result = (_a + _b).toString();
    });
  }

  void _subtract() {
    setState(() {
      _result = (_a - _b).toString();
    });
  }

  void _multiply() {
    setState(() {
      _result = (_a * _b).toString();
    });
  }

  void _divide() {
    setState(() {
      if (_b == 0) {
        _result = "Can not divide by 0!";
        return;
      }
      _result = (_a / _b).toString();
    });
  }


  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text("Arithmetic"),
        backgroundColor: Theme.of(context).colorScheme.primary,
      ),
      body: Column(
        children: [
          TextField(
            decoration: InputDecoration(labelText: 'Enter first number'),
            keyboardType: TextInputType.number,
            onChanged: (value) => setState(() => _a = int.tryParse(value) ?? 0),
          ),
          TextField(
            decoration: InputDecoration(labelText: 'Enter second number'),
            keyboardType: TextInputType.number,
            onChanged: (value) => setState(() => _b = int.tryParse(value) ?? 0),
          ),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              ElevatedButton(onPressed: _add, child: Text('Add')),
              SizedBox(width: 10),
              ElevatedButton(onPressed: _subtract, child: Text('Subtract')),
              SizedBox(width: 10),
              ElevatedButton(onPressed: _divide, child: Text('Divide')),
              SizedBox(width: 10),
              ElevatedButton(onPressed: _multiply, child: Text('Multiply')),
              SizedBox(width: 10),
            ],
          ),
          SizedBox(height: 20),
          Text('Result: $_result', style: TextStyle(fontSize: 20)),
        ],
      ),
    );
  }
}
