import { useId, useState, type FormEvent } from 'react';
import { ApiError, saveMovie } from '../api';
import type { FieldErrors, Movie, MovieInput, Status } from '../types';
import { GenreOptions } from './GenreOptions';
import { RatingPicker } from './RatingPicker';
import { Modal } from './Modal';

interface Props {
  movie: Movie | null;
  focusComment: boolean;
  genres: string[];
  onClose: () => void;
  onSave: (movie: Movie) => void;
}

const MAX_TITLE_LENGTH = 200;

export function MovieForm({ movie, genres, focusComment, onClose, onSave }: Props) {
  const [title, setTitle] = useState(movie?.title ?? '');
  const [selectedGenres, setSelectedGenres] = useState(movie?.genres ?? []);
  const [year, setYear] = useState(String(movie?.year ?? new Date().getUTCFullYear()));
  const [rating, setRating] = useState(movie?.status === 'watched' ? String(movie.rating ?? '') : '');
  const [status, setStatus] = useState<Status>(movie?.status ?? 'planned');
  const [comment, setComment] = useState(movie?.comment ?? '');
  const [fields, setFields] = useState<FieldErrors>({});
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [confirmation, setConfirmation] = useState('');
  const prefix = useId();
  const titleCountId = `${prefix}-title-count`;
  const titleLength = Array.from(title).length;
  const errorId = (name: string) => `${prefix}-${name}-error`;
  const errorFor = (name: string) => fields[name]
    ? <span id={errorId(name)} className="field-error">{fields[name]}</span> : null;
  const clearError = (name: string) => setFields(current => ({ ...current, [name]: '' }));

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!confirmation && !busy) await save(false);
  }

  async function save(confirmed: boolean) {
    if (busy) return;
    setBusy(true);
    setConfirmation('');
    setFields({});
    setError('');
    const input: MovieInput = {
      title, genres: selectedGenres, status, comment,
      year: year.trim() ? Number(year) : null,
      rating: status === 'watched' && rating.trim() ? Number(rating) : null,
      confirmed_unvalidation: confirmed,
    };
    try {
      const saved = await saveMovie(input, movie?.id);
      onSave(saved);
    } catch (failure) {
      if (
        failure instanceof ApiError &&
        failure.status === 409 &&
        (failure.code === 'api_unavailable' || failure.code === 'not_confirmed') &&
        movie === null
      ) {
        setConfirmation(failure.message);
        return;
      }

      if (failure instanceof ApiError) setFields(failure.fields);
      setError(failure instanceof Error ? failure.message : 'Не удалось сохранить фильм');
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal variant="form" title={movie ? 'Редактировать фильм' : 'Новый фильм'} onClose={onClose} busy={busy}>
      <form onSubmit={submit} noValidate>
        <fieldset disabled={busy}>
          <div className="form-grid">
            <div>
              <label htmlFor={`${prefix}-title`}>Название</label>
              <small id={titleCountId}>{titleLength}/{MAX_TITLE_LENGTH}</small>
              <input id={`${prefix}-title`} data-initial-focus={!focusComment} value={title}
                onChange={event => {
                  setTitle(Array.from(event.target.value).slice(0, MAX_TITLE_LENGTH).join(''));
                  clearError('title');
                  setConfirmation('');
                }}
                aria-invalid={!!fields.title}
                aria-describedby={fields.title ? `${errorId('title')} ${titleCountId}` : titleCountId} />
              {errorFor('title')}
            </div>
            <div>
              <label htmlFor={`${prefix}-year`}>Год</label>
              <input id={`${prefix}-year`} type="number" step="1" min={1895}
                max={new Date().getUTCFullYear() + (status === 'planned' ? 2 : 0)} value={year}
                onChange={event => { setYear(event.target.value); clearError('year'); setConfirmation(''); }}
                aria-invalid={!!fields.year} aria-describedby={fields.year ? errorId('year') : undefined} />
              {errorFor('year')}
            </div>
          </div>
          <fieldset className="genres" aria-describedby={fields.genres ? errorId('genres') : undefined}>
            <legend>Жанры</legend>
            <GenreOptions genres={genres} selected={selectedGenres} onChange={values => {
              setSelectedGenres(values);
              clearError('genres');
            }} />
            {errorFor('genres')}
          </fieldset>
          <div className="viewing">
            <fieldset>
              <legend>Статус</legend>
              <div className="segments">
                {(['planned', 'in progress', 'watched'] as Status[]).map(value => <label key={value}>
                  <input type="radio" name="viewing" checked={status === value} onChange={() => {
                    setStatus(value);
                    clearError('status');
                    clearError('rating');
                    clearError('year');
                  }} />
                  {value === 'planned' ? 'В планах'
                    : value === 'watched' ? 'Посмотрел'
                    : 'Смотрю'
                  }
                </label>)}
              </div>
              {errorFor('status')}
            </fieldset>
            {status === 'watched' && <div>
              <RatingPicker value={rating} error={fields.rating ? errorId('rating') : undefined}
                onChange={value => { setRating(value); clearError('rating'); }} />
              {errorFor('rating')}
            </div>}
          </div>
          <label htmlFor={`${prefix}-comment`}>Комментарий</label>
          <small>{comment.length}/1000</small>
          <textarea id={`${prefix}-comment`} data-initial-focus={focusComment} rows={3} maxLength={1000} value={comment}
            onChange={event => { setComment(event.target.value); clearError('comment'); }}
            aria-invalid={!!fields.comment} aria-describedby={fields.comment ? errorId('comment') : undefined} />
          {errorFor('comment')}
          {!movie && !confirmation && <p className="hint">При сохранении проверим название и год во внешнем каталоге.</p>}
          {movie && (title.trim() !== movie.title || Number(year) !== movie.year) && (movie.is_validated || movie.poster_url) &&
            <p className="confirmation-message">При изменении названия или года постер и результат проверки будут сброшены.</p>}
          {error && <p role="alert" className="field-error">{error}</p>}
          {fields.body && <p className="field-error">{fields.body}</p>}
          {confirmation && (
            <p className="confirmation-message" role="alert">
              {confirmation}
            </p>
          )}
          <div className="modal-actions">
            {confirmation ? (
              <>
                <button type="button" onClick={() => setConfirmation('')}>
                  Вернуться
                </button>
                <button
                  className="primary"
                  type="button"
                  onClick={() => save(true)}
                >
                  Добавить без проверки
                </button>
              </>
            ) : (
              <>
                <button type="button" onClick={onClose}>
                  Отмена
                </button>
                <button className="primary" type="submit">
                  {busy ? 'Сохранение…' : 'Сохранить фильм'}
                </button>
              </>
            )}
          </div>
        </fieldset>
      </form>
    </Modal>
  );
}
