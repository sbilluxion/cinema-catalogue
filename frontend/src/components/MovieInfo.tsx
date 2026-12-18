import type { Movie } from '../types';
import './MovieInfo.css';

const defaultPoster = '/assets/images/default-postes.webp';

function Poster({ movie }: { movie: Movie }) {
  const src = (movie.poster ?? movie.poster_url)?.trim();
  const url = src && src !== 'N/A' ? src : defaultPoster;
  return <img key={url} className="movie-poster" src={url}
    alt="" loading="lazy" referrerPolicy="no-referrer"
    onError={event => {
      const image = event.currentTarget;
      if (image.getAttribute('src') !== defaultPoster) image.src = defaultPoster;
    }} />;
}

function genresOf(movie: Movie) {
  const genres = movie.genres?.length ? movie.genres : [movie.genre];
  return [...new Set(genres.map(value => value?.trim() ?? '').filter(Boolean))];
}

function Validation({ movie, explain = false }: { movie: Movie; explain?: boolean }) {
  const verified = movie.is_validated ?? movie.validated;
  const state = verified === true ? 'validated' : verified === false ? 'unvalidated' : 'unknown';
  const hint = {
    validated: 'Фильм найден во внешнем каталоге.',
    unvalidated: 'Фильм добавлен без подтверждения из внешнего каталога.',
    unknown: 'Сервер не передал результат проверки фильма.',
  }[state];

  return <>
    <span className={`validation ${state}`} title={hint}>
      <svg viewBox="0 0 20 20" aria-hidden="true">
        <circle cx="10" cy="10" r="8" />
        {state === 'validated' ? <path d="m6 10 2.5 2.5L14 7" />
          : state === 'unvalidated' ? <path d="M6.5 10h7" />
          : <path d="M10 9v5M10 6v.2" />}
      </svg>
      {state === 'unknown' ? 'Нет данных' : state}
    </span>
    {explain && <span className="validation-hint">{hint}</span>}
  </>;
}

function Viewing({ movie }: { movie: Movie }) {
  const watched = movie.status === 'watched';
  return <span className="viewing">
    <span className={`watch-status ${movie.status}`}>{watched ? 'Посмотрел' : 'Запланировал'}</span>
    {watched && movie.rating != null && <span className="movie-score">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <path d="m12 1.5 3.2 6.7 7.3 1-5.3 5.2 1.3 7.3-6.5-3.5-6.5 3.5 1.3-7.3L1.5 9.2l7.3-1Z" />
      </svg>
      {movie.rating}/10
    </span>}
  </span>;
}

function Pencil() {
  return <svg viewBox="0 0 24 24" aria-hidden="true">
    <path d="m3 21 5-1L21 7a2 2 0 0 0 0-3l-1-1a2 2 0 0 0-3 0L4 16zM14 6l4 4" />
  </svg>;
}

interface MovieProps {
  movie: Movie;
  onEdit?: () => void;
}

interface RowProps extends MovieProps {
  onOpen: () => void;
  onDelete: () => void;
}

export function MovieRow({ movie, onEdit, onOpen, onDelete }: RowProps) {
  const genres = genresOf(movie);
  return <li className="movie-row">
    <div className="movie-summary">
      <Poster movie={movie} />
      <span className="movie-copy">
        <button className="movie-name" onClick={onOpen}>{movie.title}</button>
        <span className="movie-meta">
          {genres.length > 0 && <>
            <span className="first-genre">{genres[0]}</span>
            {genres.length > 1 && <span className="more-genres" title={genres.slice(1).join(', ')}>+{genres.length - 1}</span>}
          </>}
          <span>{genres.length > 0 && <span aria-hidden="true">· </span>}{movie.year}</span>
        </span>
        <Viewing movie={movie} />
      </span>
      <Validation movie={movie} />
    </div>
    <div className="movie-actions">
      <button disabled={!onEdit} onClick={onEdit} aria-label={`Изменить ${movie.title}`}>
        <Pencil />Изменить
      </button>
      <button className="remove" onClick={onDelete} aria-label={`Удалить ${movie.title}`}>
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M3 6h18M9 6V3h6v3M5 6l1 14q0 1 1 1h10q1 0 1-1l1-14M10 10v7m4-7v7" />
        </svg>
        Удалить
      </button>
    </div>
  </li>;
}

export function MovieDetails({ movie, onEdit }: MovieProps) {
  const genres = genresOf(movie);
  return <>
    <div className="movie-details">
      <Poster movie={movie} />
      <dl>
        <dt>Проверка фильма</dt>
        <dd><Validation movie={movie} explain /></dd>
        <dt>Год выпуска</dt><dd>{movie.year}</dd>
        <dt>Жанры</dt>
        <dd className="genre-list">
          {genres.length ? genres.map(genre => <span key={genre}>{genre}</span>) : 'Не указаны'}
        </dd>
        <dt>Статус и оценка</dt><dd><Viewing movie={movie} /></dd>
      </dl>
    </div>
    <dl className="movie-comment">
      <dt>Комментарий</dt><dd className="comment">{movie.comment?.trim() || 'Без комментария'}</dd>
    </dl>
    <div className="movie-footer">
      <span>Добавлен <time dateTime={movie.created_at}>
        {new Date(movie.created_at).toLocaleString('ru-RU', { dateStyle: 'medium', timeStyle: 'short' })}
      </time></span>
      <button className="primary" disabled={!onEdit} onClick={onEdit}><Pencil />Редактировать</button>
    </div>
  </>;
}
