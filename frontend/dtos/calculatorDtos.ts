export interface CalculateRequestDto {
  expression: string;
}

export type CalculateResponse =
  | { success: true; result: number }
  | { success: false; error: string };
