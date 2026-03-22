import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, it, expect, vi } from 'vitest';
import { CalculatorButton } from './CalculatorButton';
import type { ButtonConfig } from '../types';

const makeConfig = (overrides: Partial<ButtonConfig> = {}): ButtonConfig => ({
  label: '5',
  key: '5',
  variant: 'number',
  ...overrides,
});

describe('CalculatorButton', () => {
  it('renders the button label', () => {
    render(<CalculatorButton config={makeConfig()} onPress={vi.fn()} />);
    expect(screen.getByRole('button', { name: '5' })).toBeInTheDocument();
  });

  it('calls onPress with the correct key when clicked', async () => {
    const onPress = vi.fn();
    render(<CalculatorButton config={makeConfig({ key: '7', label: '7' })} onPress={onPress} />);
    await userEvent.click(screen.getByRole('button'));
    expect(onPress).toHaveBeenCalledOnce();
    expect(onPress).toHaveBeenCalledWith('7');
  });

  it.each([
    ['number', /number/],
    ['operator', /operator/],
    ['equals', /equals/],
    ['action', /action/],
  ] as const)('applies the %s CSS class for variant %s', (variant, classPattern) => {
    const { container } = render(
      <CalculatorButton config={makeConfig({ variant })} onPress={vi.fn()} />,
    );
    expect(container.querySelector('button')?.className).toMatch(classPattern);
  });

  it('sets gridColumn style when span is provided', () => {
    const { container } = render(
      <CalculatorButton config={makeConfig({ span: 4 })} onPress={vi.fn()} />,
    );
    expect(container.querySelector('button')).toHaveStyle({ gridColumn: 'span 4' });
  });

  it('has no gridColumn style when span is undefined', () => {
    const { container } = render(
      <CalculatorButton config={makeConfig({ span: undefined })} onPress={vi.fn()} />,
    );
    expect(container.querySelector('button')).not.toHaveStyle({ gridColumn: 'span 1' });
  });
});
