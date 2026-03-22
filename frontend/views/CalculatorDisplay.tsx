import type { CalculatorDisplayProps } from '../types';
import styles from './CalculatorDisplay.module.css';

export function CalculatorDisplay({
  expression,
  displayValue,
  isError,
}: CalculatorDisplayProps) {
  return (
    <div className={styles.display}>
      <div className={styles.expression}>{expression || '\u00A0'}</div>
      <div className={`${styles.primary} ${isError ? styles.errorValue : ''}`}>
        {displayValue}
      </div>
    </div>
  );
}
