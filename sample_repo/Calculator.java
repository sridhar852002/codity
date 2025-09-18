/**
 * Sample Java file for testing Function Extractor
 * Demonstrates various Java constructs including classes, methods, and imports.
 */

import java.util.List;
import java.util.ArrayList;
import java.util.Map;
import java.util.HashMap;

/**
 * A simple calculator class with basic arithmetic operations
 */
public class Calculator {
    private double result;
    private List<String> history;
    
    /**
     * Default constructor
     */
    public Calculator() {
        this.result = 0.0;
        this.history = new ArrayList<>();
    }
    
    /**
     * Constructor with initial value
     * @param initialValue the initial value for the calculator
     */
    public Calculator(double initialValue) {
        this.result = initialValue;
        this.history = new ArrayList<>();
    }
    
    /**
     * Add two numbers
     * @param a first number
     * @param b second number
     * @return the sum of a and b
     */
    public double add(double a, double b) {
        double sum = a + b;
        this.history.add(String.format("%.2f + %.2f = %.2f", a, b, sum));
        this.result = sum;
        return sum;
    }
    
    /**
     * Subtract two numbers
     * @param a first number
     * @param b second number
     * @return the difference of a and b
     */
    public double subtract(double a, double b) {
        double difference = a - b;
        this.history.add(String.format("%.2f - %.2f = %.2f", a, b, difference));
        this.result = difference;
        return difference;
    }
    
    /**
     * Multiply two numbers
     * @param a first number
     * @param b second number
     * @return the product of a and b
     */
    public double multiply(double a, double b) {
        double product = a * b;
        this.history.add(String.format("%.2f * %.2f = %.2f", a, b, product));
        this.result = product;
        return product;
    }
    
    /**
     * Divide two numbers
     * @param a dividend
     * @param b divisor
     * @return the quotient of a and b
     * @throws ArithmeticException if b is zero
     */
    public double divide(double a, double b) throws ArithmeticException {
        if (b == 0) {
            throw new ArithmeticException("Cannot divide by zero");
        }
        double quotient = a / b;
        this.history.add(String.format("%.2f / %.2f = %.2f", a, b, quotient));
        this.result = quotient;
        return quotient;
    }
    
    /**
     * Get the current result
     * @return the current result
     */
    public double getResult() {
        return this.result;
    }
    
    /**
     * Get the calculation history
     * @return a list of calculation history
     */
    public List<String> getHistory() {
        return new ArrayList<>(this.history);
    }
    
    /**
     * Clear the calculator
     */
    public void clear() {
        this.result = 0.0;
        this.history.clear();
    }
    
    /**
     * Static method to create a new calculator
     * @return a new Calculator instance
     */
    public static Calculator create() {
        return new Calculator();
    }
}

/**
 * An advanced calculator with additional operations
 */
class AdvancedCalculator extends Calculator {
    private Map<String, Double> variables;
    
    /**
     * Constructor for advanced calculator
     */
    public AdvancedCalculator() {
        super();
        this.variables = new HashMap<>();
    }
    
    /**
     * Calculate power
     * @param base the base number
     * @param exponent the exponent
     * @return base raised to the power of exponent
     */
    public double power(double base, double exponent) {
        double result = Math.pow(base, exponent);
        this.history.add(String.format("%.2f ^ %.2f = %.2f", base, exponent, result));
        this.result = result;
        return result;
    }
    
    /**
     * Calculate square root
     * @param number the number
     * @return the square root of the number
     * @throws ArithmeticException if number is negative
     */
    public double sqrt(double number) throws ArithmeticException {
        if (number < 0) {
            throw new ArithmeticException("Cannot calculate square root of negative number");
        }
        double result = Math.sqrt(number);
        this.history.add(String.format("sqrt(%.2f) = %.2f", number, result));
        this.result = result;
        return result;
    }
    
    /**
     * Store a variable
     * @param name the variable name
     * @param value the variable value
     */
    public void setVariable(String name, double value) {
        this.variables.put(name, value);
    }
    
    /**
     * Get a variable value
     * @param name the variable name
     * @return the variable value
     */
    public double getVariable(String name) {
        return this.variables.getOrDefault(name, 0.0);
    }
}

/**
 * Interface for calculator operations
 */
interface CalculatorOperations {
    double add(double a, double b);
    double subtract(double a, double b);
    double multiply(double a, double b);
    double divide(double a, double b);
}

/**
 * Enum for calculator modes
 */
enum CalculatorMode {
    BASIC,
    ADVANCED,
    SCIENTIFIC
}
