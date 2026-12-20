import { useEffect, useState } from 'react';
import { getMovie } from './api';
import type { Movie } from './types';

function movieId() {
  const match = /^#movie-([1-9]\d*)$/.exec(window.location.hash);
  return match ? Number(match[1]) : null;
}

export function useMovieDetails() {
  const [id, setId] = useState(movieId);
  const [movie, setMovie] = useState<Movie | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    const update = () => { setMovie(null); setId(movieId()); };
    window.addEventListener('hashchange', update);
    return () => window.removeEventListener('hashchange', update);
  }, []);

  useEffect(() => {
    setError('');
    if (!id || movie?.id === id) return;
    const controller = new AbortController();
    getMovie(id, controller.signal).then(setMovie).catch(failure => {
      if (!controller.signal.aborted) setError(failure.message || 'Не удалось открыть фильм');
    });
    return () => controller.abort();
  }, [id, movie?.id]);

  function open(next: Movie) {
    window.history.pushState({ fromCatalogue: true }, '', '#movie-' + next.id);
    setMovie(next);
    setId(next.id);
  }

  function close() {
    if (window.history.state?.fromCatalogue) window.history.back();
    else window.history.replaceState(null, '', window.location.pathname + window.location.search);
    setId(null);
    setMovie(null);
  }

  return { id, selected: movie?.id === id ? movie : null, error, open, close, setMovie };
}
