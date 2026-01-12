package main

import (
	"fmt"
	"os"
	"strconv"
)

// FizzBuzzSolution demonstrates a correct FizzBuzz implementation
// This is the reference solution for testing
func FizzBuzzSolution(n int) string {
	var result string
	for i := 1; i <= n; i++ {
		if i%15 == 0 {
			result += "FizzBuzz\n"
		} else if i%3 == 0 {
			result += "Fizz\n"
		} else if i%5 == 0 {
			result += "Buzz\n"
		} else {
			result += strconv.Itoa(i) + "\n"
		}
	}
	return result
}

// ExampleFizzBuzz is the reference implementation users should match
func ExampleFizzBuzz() {
	// Input is passed as command line argument or stdin
	if len(os.Args) > 1 {
		n, _ := strconv.Atoi(os.Args[1])
		fmt.Print(FizzBuzzSolution(n))
	} else {
		// If no args, ask for input
		var n int
		fmt.Scan(&n)
		fmt.Print(FizzBuzzSolution(n))
	}
}

/*
FIZZBUZZ PROBLEM STATEMENT
==========================

Write a program that prints the numbers from 1 to N.

Rules:
- For multiples of 3, print "Fizz" instead of the number
- For multiples of 5, print "Buzz" instead of the number
- For multiples of both 3 and 5, print "FizzBuzz"

Example Input: 15
Example Output:
1
2
Fizz
4
Buzz
Fizz
7
8
Fizz
Buzz
11
Fizz
13
14
FizzBuzz

TEST CASES
==========

Test Case 1: N = 15
Input: 15
Expected Output:
1
2
Fizz
4
Buzz
Fizz
7
8
Fizz
Buzz
11
Fizz
13
14
FizzBuzz

Test Case 2: N = 5
Input: 5
Expected Output:
1
2
Fizz
4
Buzz

Test Case 3: N = 1
Input: 1
Expected Output:
1

LANGUAGES SUPPORTED
====================

1. Python:
```python
n = int(input())
for i in range(1, n+1):
    if i % 15 == 0:
        print("FizzBuzz")
    elif i % 3 == 0:
        print("Fizz")
    elif i % 5 == 0:
        print("Buzz")
    else:
        print(i)
```

2. JavaScript/Node.js:
```javascript
const readline = require('readline');
const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout
});

rl.question('', (input) => {
    const n = parseInt(input);
    for (let i = 1; i <= n; i++) {
        if (i % 15 === 0) {
            console.log("FizzBuzz");
        } else if (i % 3 === 0) {
            console.log("Fizz");
        } else if (i % 5 === 0) {
            console.log("Buzz");
        } else {
            console.log(i);
        }
    }
    rl.close();
});
```

3. Go:
```go
package main

import (
	"fmt"
	"strconv"
	"os"
)

func main() {
	input := os.Args[1]
	n, _ := strconv.Atoi(input)

	for i := 1; i <= n; i++ {
		if i%15 == 0 {
			fmt.Println("FizzBuzz")
		} else if i%3 == 0 {
			fmt.Println("Fizz")
		} else if i%5 == 0 {
			fmt.Println("Buzz")
		} else {
			fmt.Println(i)
		}
	}
}
```

4. C++:
```cpp
#include <iostream>
using namespace std;

int main() {
    int n;
    cin >> n;

    for (int i = 1; i <= n; i++) {
        if (i % 15 == 0) {
            cout << "FizzBuzz" << endl;
        } else if (i % 3 == 0) {
            cout << "Fizz" << endl;
        } else if (i % 5 == 0) {
            cout << "Buzz" << endl;
        } else {
            cout << i << endl;
        }
    }
    return 0;
}
```

5. Java:
```java
import java.util.Scanner;

public class FizzBuzz {
    public static void main(String[] args) {
        Scanner sc = new Scanner(System.in);
        int n = sc.nextInt();

        for (int i = 1; i <= n; i++) {
            if (i % 15 == 0) {
                System.out.println("FizzBuzz");
            } else if (i % 3 == 0) {
                System.out.println("Fizz");
            } else if (i % 5 == 0) {
                System.out.println("Buzz");
            } else {
                System.out.println(i);
            }
        }
    }
}
```

TESTING YOUR SOLUTION
=====================

1. Submit your solution:
   POST /submit
   {
       "code": "your code here",
       "language": "python",
       "problemId": "fizzbuzz",
       "input": "15"
   }

2. Get the executionId from response

3. Validate the solution:
   POST /validate
   {
       "executionId": "your-execution-id",
       "problemId": "fizzbuzz"
   }

4. Check the results:
   - testCasesPassed: Number of test cases that passed
   - testCasesFailed: Number of test cases that failed
   - testDetails: Details of failed test cases

*/
