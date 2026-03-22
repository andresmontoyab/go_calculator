import { useCalculator } from '../hooks/useCalculator';
import { CalculatorDisplay } from './CalculatorDisplay';
import { CalculatorGrid } from './CalculatorGrid';
import styles from './Calculator.module.css';

export function Calculator() {
  const { expression, displayValue, error, handleInput, calculate } =
    useCalculator();

  return (
    <div className={styles.wrapper}>
      <div className={styles.card}>
        <header className={styles.header}>
          <span className={styles.brand}>CALC</span>
          <div className={styles.icons}>
          </div>
        </header>

        <CalculatorDisplay
          expression={expression}
          displayValue={displayValue}
          isError={error !== null}
        />

        <CalculatorGrid onInput={handleInput} onCalculate={calculate} />
      </div>
    </div>
  );
}
