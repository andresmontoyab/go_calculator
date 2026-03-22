import type { CalculateRequestDto, CalculateResponse } from '../dtos/calculatorDtos';

export async function postCalculate(
  request: CalculateRequestDto,
): Promise<CalculateResponse> {
  const response = await fetch('/calculate', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request),
  });

  if (!response.ok) {
    const text = await response.text().catch(() => '');
    return { success: false, error: text.trim() || `Server error: ${response.status}` };
  }

  const data: { result?: number; error?: string } = await response.json();

  if (typeof data.result === 'number') {
    return { success: true, result: data.result };
  }

  return { success: false, error: data.error ?? 'Unknown error' };
}
