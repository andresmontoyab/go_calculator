import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, it, expect, vi } from 'vitest';
import { CalculatorGrid } from './CalculatorGrid';

describe('CalculatorGrid', () => {
  it('renders all digit buttons', () => {
    render(<CalculatorGrid onInput={vi.fn()} onCalculate={vi.fn()} />);
    for (const digit of ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9']) {
      expect(screen.getByRole('button', { name: digit })).toBeInTheDocument();
    }
  });

  it('renders operator buttons', () => {
    render(<CalculatorGrid onInput={vi.fn()} onCalculate={vi.fn()} />);
    expect(screen.getByRole('button', { name: '×' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: '−' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: '+' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: '/' })).toBeInTheDocument();
  });

  it('renders the clear and backspace buttons', () => {
    render(<CalculatorGrid onInput={vi.fn()} onCalculate={vi.fn()} />);
    expect(screen.getByRole('button', { name: 'C' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: '⌫' })).toBeInTheDocument();
  });

  it('calls onInput with the digit key when a digit button is clicked', async () => {
    const onInput = vi.fn();
    render(<CalculatorGrid onInput={onInput} onCalculate={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: '5' }));
    expect(onInput).toHaveBeenCalledWith('5');
  });

  it('calls onInput with the operator key when an operator button is clicked', async () => {
    const onInput = vi.fn();
    render(<CalculatorGrid onInput={onInput} onCalculate={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: '+' }));
    expect(onInput).toHaveBeenCalledWith('+');
  });

  it('calls onCalculate (not onInput) when = is clicked', async () => {
    const onInput = vi.fn();
    const onCalculate = vi.fn();
    render(<CalculatorGrid onInput={onInput} onCalculate={onCalculate} />);
    await userEvent.click(screen.getByRole('button', { name: '=' }));
    expect(onCalculate).toHaveBeenCalledOnce();
    expect(onInput).not.toHaveBeenCalled();
  });

  it('calls onInput("clear") when C is clicked', async () => {
    const onInput = vi.fn();
    render(<CalculatorGrid onInput={onInput} onCalculate={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: 'C' }));
    expect(onInput).toHaveBeenCalledWith('clear');
  });

  it('calls onInput("backspace") when ⌫ is clicked', async () => {
    const onInput = vi.fn();
    render(<CalculatorGrid onInput={onInput} onCalculate={vi.fn()} />);
    await userEvent.click(screen.getByRole('button', { name: '⌫' }));
    expect(onInput).toHaveBeenCalledWith('backspace');
  });
});
