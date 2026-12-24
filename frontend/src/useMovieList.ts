import { useCallback, useEffect, useRef, useState } from 'react';
import { ApiError, listMovies } from './api';
import type { MovieList } from './types';

export function useMovieList(query: string, revision: number) {
  const [list, setList] = useState<MovieList>({ items: [], count: 0 });
  const [page, setPage] = useState(0);
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState('');
  const controller = useRef<AbortController | null>(null);

  const load = useCallback(async (nextPage: number) => {
    controller.current?.abort();
    const request = new AbortController();
    controller.current = request;
    setBusy(true);
    setError('');
    if (nextPage === 1) setPage(0);

    try {
      const result = await listMovies(query, nextPage, request.signal);
      if (request.signal.aborted) return;
      setList(previous => {
        if (nextPage === 1) return result;
        // Если между запросами добавили фильм, граница страницы могла сдвинуться.
        const ids = new Set(previous.items.map(movie => movie.id));
        const added = result.items.filter(movie => !ids.has(movie.id));
        return { items: [...previous.items, ...added], count: result.count };
      });
      // При изменении каталога между запросами следующая страница может оказаться пустой.
      setPage(result.items.length ? nextPage : 0);
    } catch (failure) {
      if (request.signal.aborted) return;
      const fields = failure instanceof ApiError ? Object.values(failure.fields).join('; ') : '';
      setError(fields || (failure instanceof Error ? failure.message : 'Не удалось загрузить фильмы'));
    } finally {
      if (!request.signal.aborted) setBusy(false);
    }
  }, [query]);

  useEffect(() => {
    load(1);
    return () => controller.current?.abort();
  }, [load, revision]);

  return {
    movies: list.items,
    count: list.count,
    loading: busy && !page,
    error: !page ? error : '',
    loadingMore: busy && page > 0,
    moreError: page > 0 ? error : '',
    hasMore: page > 0 && list.items.length < list.count,
    loadMore: () => load(page + 1),
  };
}
