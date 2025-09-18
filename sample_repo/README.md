# Function Extractor Sample Repository

This is a sample repository designed to test the Function Extractor tool. It contains code files in multiple programming languages to demonstrate the tool's language-agnostic capabilities.

## 📁 Repository Structure

```
sample_repo/
├── main.py          # Python file with functions, classes, and imports
├── utils.js         # JavaScript file with functions, classes, and imports
├── types.ts         # TypeScript file with interfaces, types, and classes
├── Calculator.java  # Java file with classes, methods, and imports
├── main.go          # Go file with functions, structs, and imports
├── config.json      # JSON configuration file
└── README.md        # This file
```

## 🧪 Testing the Function Extractor

To test the Function Extractor on this sample repository:

```bash
# Basic scan
python3 function_extractor.py sample_repo

# Save results to file
python3 function_extractor.py sample_repo -o sample_results

# Test individual files
python3 function_extractor.py sample_repo/main.py --test
python3 function_extractor.py sample_repo/utils.js --test
```

## 📊 Expected Results

The Function Extractor should identify:

### Python (main.py)
- **Functions**: `main`, `async_function`, `decorated_function`, `process_data`
- **Classes**: `Calculator`, `AdvancedCalculator`
- **Methods**: `__init__`, `add`, `subtract`, `get_history`, `multiply`, `divide`
- **Imports**: `os`, `sys`, `pathlib`, `typing`, `json`

### JavaScript (utils.js)
- **Functions**: `readFile`, `writeFile`, `exportedFunction`
- **Classes**: `FileManager`, `DefaultExport`
- **Methods**: `getFullPath`, `readFileAsync`, `listFiles`, `getValue`
- **Imports**: `fs`, `path`, `useState`, `useEffect`

### TypeScript (types.ts)
- **Interfaces**: `User`, `Repository`
- **Types**: `UserRole`
- **Classes**: `UserRepository`, `UserComponent`
- **Methods**: `findById`, `save`, `delete`, `getAllUsers`, `render`, `handleUserUpdate`
- **Enums**: `Status`
- **Functions**: `processItems`, `fetchUser`, `formatValue`
- **Imports**: `Component`, `Props`

### Java (Calculator.java)
- **Classes**: `Calculator`, `AdvancedCalculator`
- **Interfaces**: `CalculatorOperations`
- **Enums**: `CalculatorMode`
- **Methods**: `add`, `subtract`, `multiply`, `divide`, `getResult`, `getHistory`, `clear`, `create`, `power`, `sqrt`, `setVariable`, `getVariable`
- **Imports**: `java.util.List`, `java.util.ArrayList`, `java.util.Map`, `java.util.HashMap`

### Go (main.go)
- **Structs**: `Person`, `Calculator`, `AdvancedCalculator`
- **Interfaces**: `MathOperations`
- **Functions**: `String`, `GetAge`, `IsAdult`, `NewCalculator`, `Add`, `Subtract`, `Multiply`, `Divide`, `GetHistory`, `ClearHistory`, `NewAdvancedCalculator`, `Power`, `Sqrt`, `Factorial`, `ProcessNumbers`, `ParseFloat`, `FormatFloat`, `main`
- **Imports**: `fmt`, `math`, `os`, `strconv`

### JSON (config.json)
- **Keys**: `name`, `version`, `description`, `main`, `scripts`, `dependencies`, `devDependencies`, `repository`, `keywords`, `author`, `license`, `engines`, `config`, `features`
- **Values**: Various configuration values

## 🎯 Success Criteria

A successful Function Extractor should:

1. **Identify all functions and classes** in each language
2. **Extract all import statements** correctly
3. **Handle different syntax styles** (ES6, TypeScript, Java, Go, etc.)
4. **Process configuration files** (JSON) appropriately
5. **Achieve 100% file coverage** (no files should be skipped)
6. **Provide accurate line and column information**
7. **Generate comprehensive output** in JSON Lines format

## 📈 Performance Expectations

- **Processing time**: Should complete in under 1 second
- **Memory usage**: Should be minimal and efficient
- **Accuracy**: Should identify all functions and imports correctly
- **Error handling**: Should handle any parsing errors gracefully

This sample repository provides a comprehensive test case for validating the Function Extractor's capabilities across multiple programming languages and file types.
