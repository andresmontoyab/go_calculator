// Component prop types — view layer only
// DTO and model types live in dtos/ and models/ respectively

export type ButtonVariant = 'number' | 'operator' | 'equals' | 'action';

export interface ButtonConfig {
  label: string;
  key: string;
  variant: ButtonVariant;
  span?: number;
}

export interface CalculatorButtonProps {
  config: ButtonConfig;
  onPress: (key: string) => void;
}

export interface CalculatorDisplayProps {
  expression: string;
  displayValue: string;
  isError: boolean;
}

export interface CalculatorGridProps {
  onInput: (key: string) => void;
  onCalculate: () => Promise<void>;
}
