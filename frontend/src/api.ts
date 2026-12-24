import type { FieldErrors, Movie, MovieInput, MovieList } from './types';

export class ApiError extends Error {
  constructor(message: string, public fields: FieldErrors = {}, public status = 0, public code = '') {
    super(message);
    this.name = 'ApiError';
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`/api${path}`, {
      ...init,
      headers: { ...(init?.body ? { 'Content-Type': 'application/json' } : {}), ...init?.headers },
    });
  } catch (error) {
    if (error instanceof Error && error.name === 'AbortError') throw error;
    throw new ApiError('Не удалось подключиться к серверу. Попробуйте ещё раз.');
  }

  const text = await response.text();
  let body: unknown;
  try { body = text ? JSON.parse(text) : undefined; } catch { body = undefined; }

  if (!response.ok) {
    const failure = body as { error?: string; message?: unknown; fields?: FieldErrors } | undefined;
    let message = typeof failure?.message === 'string' ? failure.message : 'Не удалось выполнить запрос';
    if (response.status === 400 && failure?.fields) message = 'Проверьте поля формы';
    if (response.status >= 500) message = 'Ошибка сервера. Попробуйте позже.';
    if (init?.method === 'PUT' && [404, 405, 501].includes(response.status)) {
      message = 'Не удалось сохранить изменения. Редактирование пока недоступно или фильм удалён.';
    }
    throw new ApiError(message, failure?.fields, response.status, failure?.error);
  }
  return body as T;
}

export function listMovies(query: string, page: number, signal?: AbortSignal): Promise<MovieList> {
  const params = new URLSearchParams(query);
  params.set('page', String(page));
  return request<MovieList>(`/movies?${params}`, { signal });
}

export async function listGenres(signal?: AbortSignal): Promise<string[]> {
  const response = await request<{ items: string[]; count: number }>('/genres', { signal });
  return response.items;
}

export function saveMovie(input: MovieInput, id?: number): Promise<Movie> {
  return request<Movie>(id === undefined ? '/movies' : `/movies/${id}`, {
    method: id === undefined ? 'POST' : 'PUT',
    body: JSON.stringify(input),
  });
}

export async function deleteMovie(id: number): Promise<void> {
  await request<{ deleted: boolean }>(`/movies/${id}`, { method: 'DELETE' });
}

export function getMovie(id: number, signal: AbortSignal): Promise<Movie> {
  return request<Movie>(`/movies/${id}`, { signal });
}
