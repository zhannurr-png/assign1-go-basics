## Questions
### 1. Library keeps books in a map, and BankAccount keeps transactions in a slice. Why does each collection fit its job? What would get worse if you swapped them?

In library.go, the Library struct uses map[string]Book because every book has a unique id. This makes it easy to find book by its ID and check if it already exists. In bank.go, BankAccount uses a slice of transactions because transactions are stored as a history in the order they happen. If I swapped these collections, finding books by ID would be less convenient. And storing transactions in a map could make the history harder to manage in the correct order.

### 2. Name one of your methods that must have a pointer receiver. What exactly goes wrong with a value receiver, and how did you check it?

Deposit and Withdraw methods in bank.go must use pointer receivers because they change the account balance and transaction history. If I used value receivers, the methods would work with a copy of the account, so the original balance and history wouldn't be updated. I checked this by depositing 100 and then checking the balance. The balance became 100, which showed that the original account was updated.

### 3. Company keeps two kinds of employees in one map. How does ListEmployees print the right details for each kind without knowing the concrete type?

In company.go, the Company struct stores employees in a map[uint64]Employee. Both FullTimeEmployee and PartTimeEmployee implement the Employee interface by having the GetDetails() method. In ListEmployees, I loop through the map and call GetDetails() for each employee. Go automatically uses the correct method depending on the actual employee type. This allows me to print different employee details without checking their concrete types.

### 4. Change request (describe, do not implement): the library must list available books in the order they were added. What do you change in your types and methods, and why?

Currently, in library.go, books are stored in a map, and Go maps do not guarantee insertion order. To keep the original order, I would add a slice of book IDs to the Library struct. In AddBook, I would append the new book ID to this slice after checking that the ID isn't duplicated. Then, in ListAvailableBooks I would loop through the ID slice and get each book from the map. Finally, I could keep fast book lookup and also display available books in the order they were added.

### 5. Checkpoint: what did your reviewer find, and what did you change after it?
During the checkpoint, my reviewer found that go vet ./... reported six warnings about unkeyed struct literals in main.go. I fixed these warnings by adding field names when creating the shapes and employee structs. Also changed the initial bank account balance from 100000 to 0 to make testing easier.

## Checkpoint – week 2 practice, 18.12.2026

Zhannur, SE-2524. Reviewer: Balnur.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 4.
- Sabotage: found the bug in 0:51, 0 hint(s) – History lies.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note                |
| --- | -------------------- | ------ | ------------------- |
| 1   | go run, menu, go vet | Failed | go vet isn't empty  |
| 2   | Library errors       | Passed | book X9 isn't found |
| 3   | Shapes 3-4-5         | Passed | –                   |
| 4   | Bank edge cases      | Passed | –                   |

- The clearest name, and why: ListAvailableBooks - clearly describes the function's purpose.
- The least clear name, and why: a - used as a receiver name in BankAccount methods.

#### Requirements sweep

| ID  | Requirement                                                                       | Result  | Note               |
| --- | --------------------------------------------------------------------------------- | ------- | ------------------ |
| P1  | Four lowercase packages; only main.go has package main                            | OK      | –                  |
| P2  | go run . works and go vet ./... is clean                                          | Problem | go vet isn't empty |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK      | –                  |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK      | –                  |
| L3  | AddBook refuses a duplicate ID                                                    | OK      | –                  |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK      | –                  |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK      | –                  |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK      | –                  |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK      | –                  |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK      | –                  |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK      | –                  |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK      | –                  |
| C1  | Employee interface with GetDetails() string                                       | OK      | –                  |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK      | –                  |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK      | –                  |
| C4  | AddEmployee refuses a duplicate ID                                                | OK      | –                  |
| C5  | ListEmployees prints the details of every employee                                | OK      | –                  |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK      | –                  |
| B2  | Deposit refuses 0 and negative amounts                                            | OK      | –                  |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK      | –                  |
| B4  | GetBalance() returns the balance                                                  | OK      | –                  |
| B5  | Only successful operations go into the history                                    | OK      | –                  |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK      | –                  |

### Fix before Sunday 23:59

- [ ] P2 – go run, menu, go vet: go vet isn't empty _(Official check by Balnur)_
- [ ] P2 – go vet isn't empty _(Official check by Balnur)_

### Ping-pong cards I answered

| Card                  | Req. | Topic                 | Result | My prediction                                         | Did what A1 asks |
| --------------------- | ---- | --------------------- | ------ | ----------------------------------------------------- | ---------------- |
| Who prints the error? | L4   | Errors and edge cases | ✓      | –                                                     | yes              |
| go vet                | P2   | Packages and names    | ✓      | fmt.Printf format %d has arg "x" of wrong type string | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                              | Result |
| ------------------------------------------------------------------------------ | -------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | name: Transactions type: []string      | ✓      |
| The exact error message when you borrow a book that does not exist.            | book (id) isn't found                  | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposite, Withdraw, GetBalance         | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | using the %T format verb in fmt.Printf | ✓      |
| Key type and value type of the map in Company.                                 | key type: uint64 value: Employee       | ✓      |

### To revise before the Defence Quiz

- Packages and names – Lecture 1: capital letter = exported; one package main.

### What I changed after the checkpoint

#### P2 - Fixed go vet warnings

The `go vet ./...` command reported six warnings about unkeyed struct literals in `main.go`.

I fixed them by using keyed fields when creating `Rectangle`, `Circle`, `Square`, `Triangle`, `FullTimeEmployee`, and `PartTimeEmployee` structs.

After the changes, I ran `go vet ./...` again. The command produced no output, confirming that the warnings were resolved.

#### Bank - Updated the initial account balance
I changed the initial bank account balance from `100000` to `0` to make it easier to test deposits and insufficient funds scenarios.