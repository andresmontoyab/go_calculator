export interface CalculatorState {
  expression: string;
  displayValue: string;
  isLoading: boolean;
  error: string | null;
}

export interface UseCalculatorReturn extends CalculatorState {
  handleInput: (key: string) => void;
  calculate: () => Promise<void>;
  clear: () => void;
}
