package main

import (
	"math"
	"testing"
)

func TestAdd(t *testing.T) {
	calc := &Calculator{}
	result := calc.Add(2, 3)
	expected := 5.0
	if result != expected {
		t.Errorf("Add(2, 3) = %.2f; want %.2f", result, expected)
	}
}

func TestSubtract(t *testing.T) {
	calc := &Calculator{}
	result := calc.Subtract(5, 3)
	expected := 2.0
	if result != expected {
		t.Errorf("Subtract(5, 3) = %.2f; want %.2f", result, expected)
	}
}

func TestMultiply(t *testing.T) {
	calc := &Calculator{}
	result := calc.Multiply(4, 3)
	expected := 12.0
	if result != expected {
		t.Errorf("Multiply(4, 3) = %.2f; want %.2f", result, expected)
	}
}

func TestDivide(t *testing.T) {
	calc := &Calculator{}
	
	// Test normal division
	result, err := calc.Divide(10, 2)
	if err != nil {
		t.Errorf("Divide(10, 2) returned error: %v", err)
	}
	if result != 5.0 {
		t.Errorf("Divide(10, 2) = %.2f; want 5.0", result)
	}
	
	// Test division by zero
	_, err = calc.Divide(10, 0)
	if err == nil {
		t.Error("Divide(10, 0) should return error for division by zero")
	}
}

func TestComplexCalculation(t *testing.T) {
	calc := &Calculator{}
	result := calc.ComplexCalculation(2, 3)
	// This test will fail because of the bug in ComplexCalculation
	// Expected: (2 + 3) * 2 + 1 = 11
	// Actual: (2 + 3) * 2 - 1 = 9
	expected := 11.0
	if math.Abs(result-expected) > 0.001 {
		t.Errorf("ComplexCalculation(2, 3) = %.2f; want %.2f", result, expected)
	}
}

func TestPower(t *testing.T) {
	calc := &Calculator{}
	result := calc.Power(2, 3)
	expected := 8.0
	if result != expected {
		t.Errorf("Power(2, 3) = %.2f; want %.2f", result, expected)
	}
}
