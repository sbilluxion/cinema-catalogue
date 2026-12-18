import { useId, useState, type FormEvent } from 'react';
import { ApiError, saveMovie } from '../api';
import type { FieldErrors, Movie, MovieInput, Status } from '../types';
import { GenreOptions } from './GenreOptions';
import { Modal } from './Modal';

interface Props {
  movie: Movie | null;
  genres: string[];
  multipleGenres?: boolean;
  onClose: () => void;
  onSave: (movie: Movie) => void;
}

const MAX_TITLE_LENGTH = 200;

export function MovieForm({ movie, genres, multipleGenres, onClose, onSave }: Props) {
  const [title, setTitle] = useState(movie?.title ?? '');
  const [multiSelect, setMultiSelect] = useState(movie ? Array.isArray(movie.genres) : !!multipleGenres);
  const [selectedGenres, setSelectedGenres] = useState(
    movie?.genres ?? (multiSelect ? [] : [movie?.genre ?? genres[0] ?? ''])
  );
  const [year, setYear] = useState(String(movie?.year ?? new Date().getUTCFullYear()));
  const [rating, setRating] = useState(movie?.status === 'watched' ? String(movie.rating ?? '') : '');
  const [status, setStatus] = useState<Status>(movie?.status ?? 'planned');
  const [comment, setComment] = useState(movie?.comment ?? '');
  const [fields, setFields] = useState<FieldErrors>({});
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const prefix = useId();
  const titleCountId = `${prefix}-title-count`;
  const titleLength = Array.from(title).length;
  const errorId = (name: string) => `${prefix}-${name}-error`;
  const errorFor = (name: string) => fields[name]
    ? <span id={errorId(name)} className="field-error">{fields[name]}</span> : null;
  const clearError = (name: string) => setFields(current => ({ ...current, [name]: '' }));

  async function submit(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setFields({});
    setError('');
    const input: MovieInput = {
      title, status, comment,
      ...(multiSelect ? { genres: selectedGenres } : { genre: selectedGenres[0] }),
      year: year.trim() ? Number(year) : null,
      rating: status === 'watched' && rating.trim() ? Number(rating) : null,
    };
    try {
      const saved = await saveMovie(input, movie?.id);
      onSave(saved);
    } catch (failure) {
      if (!movie && multipleGenres === undefined && !multiSelect &&
          failure instanceof ApiError && failure.status === 400 && failure.code === 'invalid_json') {
        setMultiSelect(true);
        setError('Проверьте выбранные жанры и сохраните фильм ещё раз.');
        return;
      }
      if (failure instanceof ApiError) setFields(failure.fields);
      setError(failure instanceof Error ? failure.message : 'Не удалось сохранить фильм');
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal title={movie ? 'Редактировать фильм' : 'Новый фильм'} onClose={onClose} busy={busy}>
      <form onSubmit={submit} noValidate>
        <fieldset disabled={busy}>
          <label htmlFor={`${prefix}-title`}>Название</label>
          <input id={`${prefix}-title`} autoFocus value={title}
            onChange={event => {
              const characters = Array.from(event.target.value);
              setTitle(characters.slice(0, MAX_TITLE_LENGTH).join(''));
              clearError('title');
            }}
            aria-invalid={!!fields.title}
            aria-describedby={fields.title ? `${errorId('title')} ${titleCountId}` : titleCountId} />
          {errorFor('title')}
          <small id={titleCountId} className="character-count">{titleLength}/{MAX_TITLE_LENGTH}</small>
          {multiSelect && <fieldset className="genres" aria-describedby={fields.genres ? errorId('genres') : undefined}>
            <legend>Жанры</legend>
            <GenreOptions genres={genres} selected={selectedGenres} onChange={values => {
              setSelectedGenres(values);
              clearError('genres');
            }} />
            {errorFor('genres')}
          </fieldset>}
          <div className="form-grid">
            {!multiSelect && <div>
              <label htmlFor={`${prefix}-genre`}>Жанр</label>
              <select id={`${prefix}-genre`} value={selectedGenres[0]}
                onChange={event => { setSelectedGenres([event.target.value]); clearError('genre'); }}
                aria-invalid={!!fields.genre} aria-describedby={fields.genre ? errorId('genre') : undefined}>
                <option value="" disabled>Выберите жанр</option>
                {genres.map(value => <option key={value} value={value}>{value}</option>)}
              </select>
              {errorFor('genre')}
            </div>}
            <div>
              <label htmlFor={`${prefix}-status`}>Статус</label>
              <select id={`${prefix}-status`} value={status}
                onChange={event => {
                  const nextStatus = event.target.value as Status;
                  setStatus(nextStatus);
                  clearError('status');
                  if (nextStatus === 'planned') {
                    setRating('');
                    clearError('rating');
                  }
                }}
                aria-invalid={!!fields.status} aria-describedby={fields.status ? errorId('status') : undefined}>
                <option value="planned">Запланировал</option>
                <option value="watched">Посмотрел</option>
              </select>
              {errorFor('status')}
            </div>
            <div>
              <label htmlFor={`${prefix}-year`}>Год</label>
              <input id={`${prefix}-year`} type="number" step="1" min={1895}
                max={new Date().getUTCFullYear() + (status === 'planned' ? 2 : 0)} value={year}
                onChange={event => { setYear(event.target.value); clearError('year'); }}
                aria-invalid={!!fields.year} aria-describedby={fields.year ? errorId('year') : undefined} />
              {errorFor('year')}
            </div>
            {status === 'watched' && <div>
              <label htmlFor={`${prefix}-rating`}>Оценка · 1–10</label>
              <input id={`${prefix}-rating`} type="number" step="1" min={1} max={10} value={rating} required
                onChange={event => { setRating(event.target.value); clearError('rating'); }}
                aria-invalid={!!fields.rating} aria-describedby={fields.rating ? errorId('rating') : undefined} />
              {errorFor('rating')}
            </div>}
          </div>
          <label htmlFor={`${prefix}-comment`}>Комментарий</label>
          <textarea id={`${prefix}-comment`} rows={4} maxLength={1000} value={comment}
            onChange={event => { setComment(event.target.value); clearError('comment'); }}
            aria-invalid={!!fields.comment} aria-describedby={fields.comment ? errorId('comment') : undefined} />
          {errorFor('comment')}
          <small className="character-count">{comment.length}/1000</small>
          {error && <p role="alert" className="field-error">{error}</p>}
          {fields.body && <p className="field-error">{fields.body}</p>}
          <div className="modal-actions">
            <button type="button" onClick={onClose}>Отмена</button>
            <button className="primary" type="submit">{busy ? 'Сохранение…' : 'Сохранить фильм'}</button>
          </div>
        </fieldset>
      </form>
    </Modal>
  );
}
