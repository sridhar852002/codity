#!/usr/bin/env python3
"""
Sample Python file for testing Function Extractor
Demonstrates various Python constructs including functions, classes, and imports.
"""

import os
import sys
from pathlib import Path
from typing import List, Dict, Optional
import json

def main():
    """Main entry point for the application"""
    print("Hello, World!")
    return 0

class Calculator:
    """A simple calculator class"""
    
    def __init__(self):
        """Initialize the calculator"""
        self.history = []
    
    def add(self, a: float, b: float) -> float:
        """Add two numbers"""
        result = a + b
        self.history.append(f"{a} + {b} = {result}")
        return result
    
    def subtract(self, a: float, b: float) -> float:
        """Subtract two numbers"""
        result = a - b
        self.history.append(f"{a} - {b} = {result}")
        return result
    
    def get_history(self) -> List[str]:
        """Get calculation history"""
        return self.history.copy()

class AdvancedCalculator(Calculator):
    """An advanced calculator with more operations"""
    
    def multiply(self, a: float, b: float) -> float:
        """Multiply two numbers"""
        result = a * b
        self.history.append(f"{a} * {b} = {result}")
        return result
    
    def divide(self, a: float, b: float) -> float:
        """Divide two numbers"""
        if b == 0:
            raise ValueError("Cannot divide by zero")
        result = a / b
        self.history.append(f"{a} / {b} = {result}")
        return result

async def async_function():
    """An async function example"""
    await asyncio.sleep(1)
    return "Async result"

@decorator
def decorated_function():
    """A decorated function"""
    return "Decorated result"

def process_data(data: Dict[str, any]) -> Optional[str]:
    """Process some data and return a string"""
    if not data:
        return None
    
    try:
        result = json.dumps(data, indent=2)
        return result
    except Exception as e:
        print(f"Error processing data: {e}")
        return None

if __name__ == "__main__":
    calc = AdvancedCalculator()
    result = calc.add(5, 3)
    print(f"5 + 3 = {result}")
    
    sys.exit(main())
