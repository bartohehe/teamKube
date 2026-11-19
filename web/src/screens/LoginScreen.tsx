import { useState, type FormEvent } from 'react';
import { login, LoginError } from '../api/session';
import { MessageWindow } from '../components/MessageWindow';
import { formatDuration } from '../text/format';
import { ui } from '../text/pl';

interface LoginScreenProps {
  /** Called after a successful login. */
  onLogin: () => void;
  /** The previous session ended (expired or logged out elsewhere). */
  expired?: boolean;
}

/**
 * The only screen without a session. It reuses the panel's own pieces (a
 * window, a text field, a command and the message window for feedback),
 * so it needs no new components.
 */
export function LoginScreen({ onLogin, expired }: LoginScreenProps) {
  const [password, setPassword] = useState('');
  const [sending, setSending] = useState(false);
  const [message, setMessage] = useState<string | null>(null);

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (sending || password === '') return;
    setSending(true);
    setMessage(ui.login.checking);
    try {
      await login(password);
      onLogin();
    } catch (err) {
      setPassword('');
      setMessage(loginMessage(err));
      setSending(false);
    }
  };

  const idle = expired ? ui.login.expired : ui.login.idle;
  return (
    <div className="page">
      <main className="window login">
        <h1 className="screen__title">{ui.login.title}</h1>
        <p className="login__intro">{ui.login.intro}</p>
        <form className="login__form" onSubmit={submit}>
          {/* A fixed user name helps password managers file the password. */}
          <input type="text" name="username" autoComplete="username" value="teamkube" readOnly hidden />
          <label className="dialog__field">
            <span>{ui.login.password}</span>
            <input
              className="field"
              type="password"
              name="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              // The login screen has a single field; starting there saves a click.
              autoFocus
              required
            />
          </label>
          <button type="submit" className="cmd" disabled={sending || password === ''}>
            <span className="cmd__title">{ui.login.submit}</span>
            <span className="cmd__sub">{ui.login.submitSub}</span>
          </button>
        </form>
      </main>
      <MessageWindow text={message ?? idle} isResult={message != null && !sending} />
    </div>
  );
}

function loginMessage(err: unknown): string {
  if (!(err instanceof LoginError)) return ui.login.other;
  switch (err.code) {
    case 'bad_password':
      return ui.login.badPassword;
    case 'too_many_attempts':
      return ui.login.tooMany(formatDuration(err.retryAfter * 1000));
    case 'network':
      return ui.login.network;
    default:
      return ui.login.other;
  }
}
