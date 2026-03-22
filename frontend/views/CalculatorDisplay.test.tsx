import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import { CalculatorDisplay } from './CalculatorDisplay';

describe('CalculatorDisplay', () => {
  it('renders the expression in the secondary line', () => {
    render(<CalculatorDisplay expression="12+3" displayValue="3" isError={false} />);
    expect(screen.getByText('12+3')).toBeInTheDocument();
  });

  it('renders the displayValue in the primary line', () => {
    render(<CalculatorDisplay expression="" displayValue="42" isError={false} />);
    expect(screen.getByText('42')).toBeInTheDocument();
  });

  it('shows a non-breaking space when expression is empty', () => {
    const { container } = render(
      <CalculatorDisplay expression="" displayValue="0" isError={false} />,
    );
    const expressionEl = container.querySelector('[class*="expression"]');
    expect(expressionEl?.textContent).toBe('\u00A0');
  });

  it('applies the error class to the primary line when isError is true', () => {
    const { container } = render(
      <CalculatorDisplay expression="12+3" displayValue="Error" isError={true} />,
    );
    const primaryEl = container.querySelector('[class*="primary"]');
    expect(primaryEl?.className).toMatch(/errorValue/);
  });

  it('does not apply the error class when isError is false', () => {
    const { container } = render(
      <CalculatorDisplay expression="12+3" displayValue="42" isError={false} />,
    );
    const primaryEl = container.querySelector('[class*="primary"]');
    expect(primaryEl?.className).not.toMatch(/errorValue/);
  });
});
