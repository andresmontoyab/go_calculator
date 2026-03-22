import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { Calculator } from './Calculator';
import type { UseCalculatorReturn } from '../models/calculatorModel';

const mockHandleInput = vi.fn();
const mockCalculate = vi.fn();
const mockClear = vi.fn();

const defaultState: UseCalculatorReturn = {
  expression: '',
  displayValue: '0',
  isLoading: false,
  error: null,
  handleInput: mockHandleInput,
  calculate: mockCalculate,
  clear: mockClear,
};

vi.mock('../hooks/useCalculator', () => ({
  useCalculator: () => defaultState,
}));

describe('Calculator', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders without crashing', () => {
    const { container } = render(<Calculator />);
    expect(container.querySelector('[class*="primary"]')).toBeInTheDocument();
  });

  it('passes displayValue to CalculatorDisplay', () => {
    defaultState.displayValue = '42';
    const { container } = render(<Calculator />);
    expect(container.querySelector('[class*="primary"]')?.textContent).toBe('42');
    defaultState.displayValue = '0';
  });

  it('passes expression to CalculatorDisplay', () => {
    defaultState.expression = '10+2';
    const { container } = render(<Calculator />);
    expect(container.querySelector('[class*="expression"]')?.textContent).toBe('10+2');
    defaultState.expression = '';
  });

  it('sets isError=false on CalculatorDisplay when error is null', () => {
    defaultState.error = null;
    const { container } = render(<Calculator />);
    const primaryEl = container.querySelector('[class*="primary"]');
    expect(primaryEl?.className).not.toMatch(/errorValue/);
  });

  it('sets isError=true on CalculatorDisplay when error is a string', () => {
    defaultState.error = 'Network error';
    defaultState.displayValue = 'Network error';
    const { container } = render(<Calculator />);
    const primaryEl = container.querySelector('[class*="primary"]');
    expect(primaryEl?.className).toMatch(/errorValue/);
    defaultState.error = null;
    defaultState.displayValue = '0';
  });

  it('calls handleInput when a digit button is clicked', async () => {
    render(<Calculator />);
    await userEvent.click(screen.getByRole('button', { name: '7' }));
    expect(mockHandleInput).toHaveBeenCalledWith('7');
  });

  it('calls calculate when = is clicked', async () => {
    render(<Calculator />);
    await userEvent.click(screen.getByRole('button', { name: '=' }));
    expect(mockCalculate).toHaveBeenCalledOnce();
  });
});
