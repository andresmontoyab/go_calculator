import type { ButtonConfig, CalculatorGridProps } from '../types';
import { CalculatorButton } from './CalculatorButton';
import styles from './CalculatorGrid.module.css';

const BUTTON_LAYOUT: ButtonConfig[][] = [
  [
    { label: 'C',  key: 'clear',     variant: 'action' },
    { label: '⌫', key: 'backspace', variant: 'action' },
    { label: '/',  key: '/',         variant: 'operator' },
    { label: '×',  key: '*',         variant: 'operator' },
  ],
  [
    { label: '7', key: '7', variant: 'number' },
    { label: '8', key: '8', variant: 'number' },
    { label: '9', key: '9', variant: 'number' },
    { label: '−', key: '-', variant: 'operator' },
  ],
  [
    { label: '4', key: '4', variant: 'number' },
    { label: '5', key: '5', variant: 'number' },
    { label: '6', key: '6', variant: 'number' },
    { label: '+', key: '+', variant: 'operator' },
  ],
  [
    { label: '1', key: '1', variant: 'number' },
    { label: '2', key: '2', variant: 'number' },
    { label: '3', key: '3', variant: 'number' },
    { label: '.', key: '.', variant: 'number' },
  ],
  [
    { label: '0', key: '0', variant: 'number', span: 4 },
  ],
  [
    { label: '=', key: '=', variant: 'equals', span: 4 },
  ],
];

export function CalculatorGrid({ onInput, onCalculate }: CalculatorGridProps) {
  const handlePress = (key: string): void => {
    if (key === '=') {
      onCalculate();
    } else {
      onInput(key);
    }
  };

  return (
    <div className={styles.grid}>
      {BUTTON_LAYOUT.flat().map((config, index) => (
        <CalculatorButton
          key={`${config.key}-${index}`}
          config={config}
          onPress={handlePress}
        />
      ))}
    </div>
  );
}
