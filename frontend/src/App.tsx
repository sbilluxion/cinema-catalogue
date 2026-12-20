import { useEffect, useRef, useState } from 'react';
import { ApiError, deleteMovie, listGenres, listMovies } from './api';
import { ArrowDownWideNarrow, ArrowUpWideNarrow, ChevronDown, Moon, Plus, Search, Sun, X } from 'lucide-react';
import { useMovieDetails } from './useMovieDetails';
import { Filters } from './components/Filters';
import { Modal } from './components/Modal';
import { MovieForm } from './components/MovieForm';
import { MovieDetails, MovieCard } from './components/MovieInfo';
import type { Movie } from './types';

const errorMessage = (error: unknown) => error instanceof Error ? error.message : 'Не удалось загрузить данные';

export default function App() {
  const [query, setQuery] = useState(() => window.location.search);
  const params = new URLSearchParams(query);
  const selectedGenres = [...new Set([...params.getAll('genre'), ...params.getAll('genres')]
    .flatMap(value => value.split(',')).map(value => value.trim()).filter(Boolean))];
  const [movies, setMovies] = useState<Movie[]>([]);
  const [count, setCount] = useState(0);
  const [genres, setGenres] = useState<string[]>([]);
  const [genreError, setGenreError] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [revision, setRevision] = useState(0);
  const details = useMovieDetails();
  const { selected } = details;
  const [editing, setEditing] = useState<Movie | null | undefined>(undefined);
  const [deleting, setDeleting] = useState<Movie | null>(null);
  const [deleteError, setDeleteError] = useState('');
  const [deletingBusy, setDeletingBusy] = useState(false);
  const [notice, setNotice] = useState('');
  const [night, setNight] = useState(() => localStorage.getItem('theme') === 'night');
  const [focusComment, setFocusComment] = useState(false);
  const requestId = useRef(0);

  useEffect(() => {
    document.documentElement.dataset.theme = night ? 'night' : 'day';
    localStorage.setItem('theme', night ? 'night' : 'day');
  }, [night]);

  useEffect(() => {
    if (!notice) return;
    const timer = window.setTimeout(() => setNotice(''), 4500);
    return () => window.clearTimeout(timer);
  }, [notice]);

  useEffect(() => {
    const update = () => setQuery(window.location.search);
    window.addEventListener('popstate', update);
    return () => window.removeEventListener('popstate', update);
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    setGenreError('');
    listGenres(controller.signal).then(setGenres).catch(failure => {
      if (failure.name !== 'AbortError') setGenreError(errorMessage(failure));
    });
    return () => controller.abort();
  }, [revision]);

  useEffect(() => {
    const controller = new AbortController();
    const id = ++requestId.current;
    setLoading(true);
    setError('');
    listMovies(query, controller.signal).then(result => {
      if (id !== requestId.current) return;
      setMovies(result.items);
      setCount(result.count);
    }).catch(failure => {
      if (failure.name !== 'AbortError' && id === requestId.current) {
        const details = failure instanceof ApiError ? Object.values(failure.fields).join('; ') : '';
        setError(details || errorMessage(failure));
      }
    }).finally(() => { if (id === requestId.current) setLoading(false); });
    return () => controller.abort();
  }, [query, revision]);

  function applyFilters(next: URLSearchParams) {
    const search = next.size ? `?${next}` : '';
    if (search === window.location.search) return;
    window.history.pushState(null, '', window.location.pathname + search);
    setQuery(search);
    setNotice('');
  }

  function filter(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value); else next.delete(key);
    applyFilters(next);
  }

  function filterGenres(values: string[]) {
    const next = new URLSearchParams(params);
    next.delete('genres');
    next.delete('genre');
    for (const genre of values) next.append('genre', genre);
    applyFilters(next);
  }

  function resetFilters() {
    applyFilters(new URLSearchParams());
  }

  function refresh(message: string) {
    setRevision(value => value + 1);
    setNotice(message);
    setEditing(undefined);
  }

  async function remove() {
    if (!deleting) return;
    setDeletingBusy(true);
    setDeleteError('');
    try {
      await deleteMovie(deleting.id);
      setDeleting(null);
      refresh('Фильм удалён');
    } catch (failure) {
      setDeleteError(errorMessage(failure));
    } finally { setDeletingBusy(false); }
  }

  const ascending = params.get('sort') === 'asc';
  const search = params.get('q') ?? '';
  const themeLabel = night ? 'Включить светлую тему' : 'Включить тёмную тему';

  return <>
    <header>
      <div className="container topbar">
        <a className="brand" href="/"><span>КИНО</span>Каталог</a>
        <div className="search">
          <Search />
          <input aria-label="Поиск по названию" placeholder="Найти по названию" maxLength={200} value={search}
            onChange={event => filter('q', event.target.value)} />
          {search && <button className="icon" aria-label="Очистить поиск" onClick={() => filter('q', '')}><X /></button>}
        </div>
        <div className="tools">
          <button className="icon theme" aria-label={themeLabel} title={themeLabel} onClick={() => setNight(!night)}>
            {night ? <Sun /> : <Moon />}
          </button>
          <button className="add" disabled={!genres.length} onClick={() => {
            setNotice(''); setEditing(null);
          }} aria-label="Добавить фильм"><Plus />Добавить<span> фильм</span></button>
        </div>
      </div>
    </header>
    <main className="container">
      {genreError && <p role="alert" className="load-error">
        Жанры не загружены. {genreError}{' '}
        <button className="link" onClick={() => setRevision(value => value + 1)}>Повторить</button>
      </p>}
      <div className="catalogue">
        <h1>Мои фильмы <span className="count" aria-live="polite">{error ? '—' : loading ? '…' : count}</span></h1>
        <Filters genres={genres} selected={selectedGenres} status={params.get('status') ?? 'all'}
          onStatus={value => filter('status', value === 'all' ? '' : value)}
          onGenres={filterGenres} reset={resetFilters} />
        <label className="sort">
          {ascending ? <ArrowUpWideNarrow /> : <ArrowDownWideNarrow />}
          <span aria-hidden="true">По оценке {ascending ? '↑' : '↓'}</span>
          <select aria-label="Сортировка" value={ascending ? 'asc' : 'desc'}
            onChange={event => filter('sort', event.target.value)}>
            <option value="desc">Оценка по убыванию</option>
            <option value="asc">Оценка по возрастанию</option>
          </select>
          <ChevronDown />
        </label>
        <section aria-label="Каталог фильмов" aria-busy={loading}>
          {error ? <div role="alert" className="empty">
            <p>{error}</p><button className="primary" onClick={() => setRevision(value => value + 1)}>Повторить</button>
            {query && <button className="link" onClick={resetFilters}>Сбросить фильтры</button>}
          </div> : loading && !movies.length ? <p className="empty" role="status">Загрузка…</p>
            : !movies.length ? <div className="empty"><h2>Фильмы не найдены</h2>
              {query ? <button className="link" onClick={resetFilters}>Сбросить фильтры</button>
                : <button className="link" disabled={!genres.length} onClick={() => setEditing(null)}>Добавить первый фильм</button>}
            </div> : <ul className="movie-list">
              {movies.map(movie => <MovieCard key={movie.id} movie={movie}
                onOpen={() => details.open(movie)}
                onEdit={genres.length ? () => setEditing(movie) : undefined}
                onDelete={() => { setDeleting(movie); setDeleteError(''); }} />)}
            </ul>}
        </section>
      </div>
    </main>
    {notice && <div role="status" className="notice">{notice}
      <button className="icon" aria-label="Скрыть сообщение" onClick={() => setNotice('')}><X /></button>
    </div>}
    {editing !== undefined && <MovieForm movie={editing} genres={genres} focusComment={focusComment}
      onClose={() => { setEditing(undefined); setFocusComment(false); }}
      onSave={saved => {
        setFocusComment(false);
        if (selected) details.setMovie(saved);
        refresh(selected ? '' : editing ? 'Изменения сохранены' : 'Фильм добавлен');
      }} />}
    {details.id && !selected && editing === undefined && <Modal title="Карточка фильма" onClose={details.close}>
      {details.error ? <p role="alert">{details.error}</p> : <p role="status">Загрузка…</p>}
    </Modal>}
    {selected && editing === undefined && <Modal title={selected.title} variant="details" onClose={details.close}>
      <MovieDetails movie={selected} onEdit={genres.length ? () => setEditing(selected) : undefined}
        onComment={() => { setFocusComment(true); setEditing(selected); }} />
    </Modal>}
    {deleting && <Modal title="Удалить фильм?" onClose={() => setDeleting(null)} busy={deletingBusy}>
      <p>«{deleting.title}» будет удалён.</p>
      {deleteError && <p role="alert" className="field-error">{deleteError}</p>}
      <div className="modal-actions">
        <button disabled={deletingBusy} onClick={() => setDeleting(null)}>Отмена</button>
        <button className="danger" disabled={deletingBusy} onClick={remove}>
          {deletingBusy ? 'Удаление…' : 'Удалить'}
        </button>
      </div>
    </Modal>}
  </>;
}
