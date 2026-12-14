import { useEffect, useRef, useState } from 'react';
import { ApiError, deleteMovie, listGenres, listMovies } from './api';
import { GenreOptions } from './components/GenreOptions';
import { Modal } from './components/Modal';
import { MovieForm } from './components/MovieForm';
import type { Movie, Status } from './types';

const statusName = (status: Status) => status === 'watched' ? 'Посмотрел' : 'Запланировал';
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
  const [selected, setSelected] = useState<Movie | null>(null);
  const [editing, setEditing] = useState<Movie | null | undefined>(undefined);
  const [deleting, setDeleting] = useState<Movie | null>(null);
  const [deleteError, setDeleteError] = useState('');
  const [deletingBusy, setDeletingBusy] = useState(false);
  const [notice, setNotice] = useState('');
  const requestId = useRef(0);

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
      if (id === requestId.current) { setMovies(result.items); setCount(result.count); }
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
    setSelected(null);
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

  return <>
    <header><a className="brand" href="/">КИНО<span>КАТАЛОГ</span></a></header>
    <main>
      <div className="intro">
        <h1>Каталог фильмов</h1>
        <button className="primary add" disabled={!genres.length} onClick={() => {
          setNotice(''); setEditing(null);
        }}>＋ Добавить фильм</button>
      </div>
      {genreError && <p role="alert" className="load-error">
        Жанры не загружены: {genreError}{' '}
        <button onClick={() => setRevision(value => value + 1)}>Повторить</button>
      </p>}
      <section aria-label="Каталог фильмов">
        <div className="section-title">
          <h2>Мои фильмы <span className="count">{loading ? '…' : error ? '—' : count}</span></h2>
          {query && <button className="reset" onClick={resetFilters}>Сбросить фильтры</button>}
        </div>
        <div className="filters">
          <label className="search">Поиск по названию
            <input placeholder="Например, Матрица" maxLength={200} value={params.get('q') ?? ''}
              onChange={event => filter('q', event.target.value)} />
          </label>
          <div className="genre-filter">
            <label htmlFor="genre-trigger">Жанры</label>
            <button type="button" id="genre-trigger" popoverTarget="genre-picker" disabled={!genres.length}
              title={selectedGenres.join(', ') || 'Все жанры'}>
              <span>{selectedGenres[0] ?? 'Все жанры'}</span>
              {selectedGenres.length > 1 && <span className="count">+{selectedGenres.length - 1}</span>}
            </button>
            <div id="genre-picker" popover="auto">
              <fieldset>
                <legend>Любой из выбранных жанров</legend>
                <GenreOptions genres={genres} selected={selectedGenres} onChange={filterGenres} />
              </fieldset>
              <div className="genre-actions">
                <button type="button" disabled={!selectedGenres.length} onClick={() => filterGenres([])}>
                  Сбросить жанры
                </button>
                <button type="button" className="primary" popoverTarget="genre-picker" popoverTargetAction="hide">
                  Готово
                </button>
              </div>
            </div>
          </div>
          <label>Статус
            <select value={params.get('status') ?? 'all'} onChange={event => filter('status', event.target.value)}>
              <option value="all">Все фильмы</option>
              <option value="watched">Посмотрел</option>
              <option value="planned">Запланировал</option>
            </select>
          </label>
          <label>Сортировка
            <select value={params.get('sort') ?? 'desc'} onChange={event => filter('sort', event.target.value)}>
              <option value="desc">Оценка: сначала выше</option>
              <option value="asc">Оценка: сначала ниже</option>
            </select>
          </label>
        </div>
        {notice && <p role="status" className="notice">{notice}</p>}
        {error ? <div role="alert" className="empty">
          <p>{error}</p><button onClick={() => setRevision(value => value + 1)}>Повторить</button>
          <button onClick={resetFilters}>Сбросить фильтры</button>
        </div> : loading ? <p className="empty" role="status">Загрузка…</p>
          : !movies.length ? <div className="empty"><h3>Фильмы не найдены</h3>
            <p>{query ? 'Измените фильтры или добавьте фильм.' : 'Добавьте первый фильм.'}</p>
          </div> : <div className="table-wrap"><table>
            <thead><tr><th scope="col">Название</th><th scope="col">Жанры</th><th scope="col">Год</th>
              <th scope="col">Оценка</th><th scope="col">Статус</th><th scope="col"><span className="sr-only">Действия</span></th></tr></thead>
            <tbody>{movies.map(movie => <tr key={movie.id} className={movie.status === 'planned' ? 'planned' : ''}>
              <td><button className="movie-title" onClick={() => setSelected(movie)}>{movie.title}</button></td>
              <td className="movie-genres">{movie.genres.join(', ')}</td><td>{movie.year}</td>
              <td>{movie.rating === null ? '—' : <span className="rating">★ {movie.rating}<small>/10</small></span>}</td>
              <td><span className={`badge ${movie.status}`}>{statusName(movie.status)}</span></td>
              <td className="actions">
                <button disabled={!genres.length} onClick={() => setEditing(movie)} aria-label={`Изменить ${movie.title}`}>Изменить</button>
                <button className="delete" onClick={() => { setDeleting(movie); setDeleteError(''); }}
                  aria-label={`Удалить ${movie.title}`}>Удалить</button>
              </td>
            </tr>)}</tbody>
          </table></div>}
      </section>
    </main>
    {editing !== undefined && <MovieForm movie={editing} genres={genres}
      onClose={() => setEditing(undefined)} onSave={() => refresh(editing
        ? 'Изменения сохранены' : 'Фильм добавлен. Если он не виден, проверьте фильтры.')} />}
    {selected && <Modal title={selected.title} onClose={() => setSelected(null)}>
      <dl className="movie-details">
        <div>
          <dt>Год выпуска</dt>
          <dd>{selected.year}</dd>
        </div>
        <div>
          <dt>Статус</dt>
          <dd><span className={`badge ${selected.status}`}>{statusName(selected.status)}</span></dd>
        </div>
        {selected.status === 'watched' && <div>
          <dt>Оценка</dt>
          <dd className="rating">{selected.rating === null ? 'Нет оценки' : <>
            <span aria-hidden="true">★ </span>{selected.rating}<small>/10</small>
          </>}</dd>
        </div>}
        <div className="detail-row">
          <dt>Жанры</dt>
          <dd className="genre-list">
            {selected.genres.map(genre => <span key={genre}>{genre}</span>)}
          </dd>
        </div>
        <div className="detail-row">
          <dt>Комментарий</dt>
          <dd className="comment">{selected.comment.trim() || 'Без комментария'}</dd>
        </div>
      </dl>
      <div className="movie-footer">
        <span>Добавлен <time dateTime={selected.created_at}>
          {new Date(selected.created_at).toLocaleString('ru-RU', { dateStyle: 'medium', timeStyle: 'short' })}
        </time></span>
        <button className="primary" disabled={!genres.length} onClick={() => {
          setEditing(selected); setSelected(null);
        }}>Редактировать</button>
      </div>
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
