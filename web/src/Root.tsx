import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useState } from 'react';
import { snapshotKey } from './api/live';
import { logout, sessionKey, UNAUTHORIZED_EVENT, useSession } from './api/session';
import { App } from './App';
import { MessageWindow } from './components/MessageWindow';
import { LoginScreen } from './screens/LoginScreen';
import { ui } from './text/pl';

/**
 * Chooses between the login screen and the panel. The panel (and with it
 * the live stream) is mounted only with a session, so nothing asks for
 * cluster data before login.
 */
export function Root() {
  const queryClient = useQueryClient();
  const session = useSession();
  const [expired, setExpired] = useState(false);

  const signedOut = useCallback(
    (wasExpired: boolean) => {
      setExpired(wasExpired);
      queryClient.setQueryData(sessionKey, { authenticated: false });
      // Cluster data must not survive into the next session.
      queryClient.removeQueries({ queryKey: snapshotKey });
    },
    [queryClient],
  );

  // Any 401 from the API means the session ended.
  useEffect(() => {
    const onUnauthorized = () => signedOut(true);
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    return () => window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
  }, [signedOut]);

  if (!session.data) {
    return (
      <div className="page">
        <MessageWindow text={ui.login.connecting} isResult={false} />
      </div>
    );
  }
  if (!session.data.authenticated) {
    return (
      <LoginScreen
        expired={expired}
        onLogin={() => {
          setExpired(false);
          queryClient.setQueryData(sessionKey, { authenticated: true });
        }}
      />
    );
  }
  return <App onLogout={() => void logout().then(() => signedOut(false))} />;
}
