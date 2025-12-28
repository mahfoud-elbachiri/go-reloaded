# go-reloaded

## 📄 Description

**go-reloaded** is a text processing tool written in Go.
Its purpose is to read a text file, apply a series of transformations and corrections to the content, and write the modified text into a new file.

This project focuses on string manipulation, file system handling, and code organization while respecting Go best practices.
It also introduces peer auditing, where students both submit and review projects.

## 🎯 Objectives

- Reuse and improve previously written Go functions
- Build a simple text completion / editing / auto-correction tool
- Practice clean code structure and logic
- Work with files using the Go fs API
- Prepare and use tests for self-evaluation and peer audits

## 🛠️ Requirements

- **Language:** Go
- Only standard Go packages are allowed
- Code should follow good Go practices
- Unit tests are recommended

## 🚀 Usage

```bash
go run . <input_file> <output_file>
```

### Example

```bash
$ go run . sample.txt result.txt
```

## 🔄 Supported Transformations

### 🔢 Number Conversions

#### `(hex)`
Converts the previous hexadecimal number to decimal

**Example:**
```
1E (hex) → 30
```

#### `(bin)`
Converts the previous binary number to decimal

**Example:**
```
10 (bin) → 2
```

### 🔠 Text Case Transformations

| Command | Description |
|---------|-------------|
| `(up)` | Uppercase the previous word |
| `(low)` | Lowercase the previous word |
| `(cap)` | Capitalize the previous word |

**Examples:**
```
go (up) → GO
SHOUTING (low) → shouting
bridge (cap) → Bridge
```

#### With a number

Applies the transformation to the previous N words:

- `(up, 2)` → transforms the last 2 words to uppercase
- `(low, 3)` → transforms the last 3 words to lowercase
- `(cap, 6)` → capitalizes the last 6 words

### ✏️ Punctuation Rules

Punctuation marks `.,!?;:` must:
- Be attached to the previous word
- Have a space after them

**Example:**
```
"there ,and then BAMM !!"
→ "there, and then BAMM!!"
```

Groups of punctuation are preserved: `"..."`, `"!?"`

**Example:**
```
"I was thinking ... You were right"
→ "I was thinking... You were right"
```

### ❝ Quotation Marks `' '`

- Single quotes always come in pairs
- No spaces between quotes and words inside

**Examples:**
```
' awesome ' → 'awesome'
' I am the most well-known homosexual in the world '
→ 'I am the most well-known homosexual in the world'
```

### 🅰️ Article Correction

Replace `a` → `an` if the next word starts with:
- A vowel: `a`, `e`, `i`, `o`, `u`
- Or `h`

**Example:**
```
"a untold story" → "an untold story"
```

## 📂 Example

**Input:**
```
it (cap) was the best of times (up) , it was the age of foolishness (cap, 6)
```

**Output:**
```
It was the best of TIMES, It Was The Age Of Foolishness
```

## 📚 What You Will Learn

- File reading and writing in Go
- String parsing and manipulation
- Numeric conversions (binary & hexadecimal)
- Handling edge cases in text formatting
- Writing maintainable and testable Go code
- Auditing and reviewing peer projects

## ✅ Allowed Packages

- ✔ Only standard Go packages

## 👨‍💻 Author

Project developed as part of the Go curriculum.