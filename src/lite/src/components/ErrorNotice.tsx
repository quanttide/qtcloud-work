import type { UserFacingError } from '../api/client'

type Props = {
  error: UserFacingError
  onOpenConnection?: () => void
}

export function ErrorNotice({ error, onOpenConnection }: Props) {
  return (
    <div className="errorNotice" role="alert">
      <p>{error.message}</p>
      {error.needsConnection && onOpenConnection ? (
        <button type="button" className="secondaryButton" onClick={onOpenConnection}>
          去服务连接
        </button>
      ) : null}
    </div>
  )
}
