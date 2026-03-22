import { useState, useEffect, useCallback } from 'react';
import { postCalculate } from '../apis/calculatorApi';
import type { UseCalculatorReturn } from '../models/calculatorModel';

const OPERATORS = new Set(['+', '-', '*', '/']);

function isOperator(char: string): boolean {
  return OPERATORS.has(char);
}

function deriveDisplayFromExpression(expression: string): string {
  if (!expression) return '0';
  const match = expression.match(/[+\-*/]([^+\-*/]*)$/);
  if (match) return match[1] || '0';
  return expression;
}

export function useCalculator(): UseCalculatorReturn {
  const [expression, setExpression] = useState<string>('');
  const [displayValue, setDisplayValue] = useState<string>('0');
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);
  const [justCalculated, setJustCalculated] = useState<boolean>(false);

  const clear = useCallback((): void => {
    setExpression('');
    setDisplayValue('0');
    setError(null);
    setJustCalculated(false);
  }, []);

  const calculate = useCallback(async (): Promise<void> => {
    if (!expression || isOperator(expression.slice(-1))) return;

    setIsLoading(true);
    setError(null);

    try {
      const response = await postCalculate({ expression });
      if (response.success) {
        setDisplayValue(String(response.result));
        setExpression(String(response.result));
        setJustCalculated(true);
      } else {
        setError(response.error);
        setDisplayValue(response.error);
      }
    } catch {
      const msg = 'Network error';
      setError(msg);
      setDisplayValue(msg);
    } finally {
      setIsLoading(false);
    }
  }, [expression]);

  const handleInput = useCallback(
    (key: string): void => {
      // Any input dismisses error and resets to clean state
      if (error !== null) {
        setError(null);
        setExpression('');
        setDisplayValue('0');
        setJustCalculated(false);
        if (isOperator(key) || key === '=' || key === 'backspace') return;
      }

      switch (key) {
        case 'clear':
          clear();
          break;

        case '=':
          calculate();
          break;

        case 'backspace': {
          setJustCalculated(false);
          const next = justCalculated ? '' : expression.slice(0, -1);
          setExpression(next);
          setDisplayValue(deriveDisplayFromExpression(next));
          break;
        }

        default:
          if (isOperator(key)) {
            if (!expression) return; // no leading operators
            setJustCalculated(false);
            const base = isOperator(expression.slice(-1))
              ? expression.slice(0, -1) + key
              : expression + key;
            setExpression(base);
            setDisplayValue('0');
          } else {
            // digit or decimal point
            if (justCalculated) {
              // Start fresh — do not append to the previous result
              setJustCalculated(false);
              setExpression(key);
              setDisplayValue(key === '.' ? '0.' : key);
            } else {
              setExpression(expression + key);
              setDisplayValue((prev) => {
                if (prev === '0' && key !== '.') return key;
                return prev + key;
              });
            }
          }
      }
    },
    [error, expression, justCalculated, clear, calculate],
  );

  useEffect(() => {
    const handler = (e: KeyboardEvent): void => {
      if (e.key >= '0' && e.key <= '9') handleInput(e.key);
      else if (e.key === '.') handleInput('.');
      else if (OPERATORS.has(e.key)) handleInput(e.key);
      else if (e.key === 'Enter' || e.key === '=') calculate();
      else if (e.key === 'Backspace') handleInput('backspace');
      else if (e.key === 'Escape') clear();
    };

    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [handleInput, calculate, clear]);

  return { expression, displayValue, isLoading, error, handleInput, calculate, clear };
}
