import type { CalculatorButtonProps } from '../types';
import styles from './CalculatorButton.module.css';

export function CalculatorButton({ config, onPress }: CalculatorButtonProps) {
  const { label, key, variant, span } = config;

  return (
    <button
      className={`${styles.btn} ${styles[variant]}`}
      style={span !== undefined ? { gridColumn: `span ${span}` } : undefined}
      onClick={() => onPress(key)}
      aria-label={label}
      type="button"
    >
      {label}
    </button>
  );
}
