// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ActionsContext, type ActionsApi } from '../app/useActions';
import { BottomNav } from '../components/BottomNav';
import { MessageWindow } from '../components/MessageWindow';
import { crash, makeApp, makePod, makeSnapshot } from '../test/fixtures';
import { PartyScreen } from './PartyScreen';

afterEach(cleanup);

const noActions: ActionsApi = {
  records: [],
  revive: () => {},
  restart: () => {},
  dismiss: async () => false,
  renew: () => {},
  onSnapshot: () => {},
};

describe('phone party list', () => {
  const logiq = makeApp('LogiQ', [makePod('api-0', { ready: false, effect: crash, trouble: true }), makePod('web-0'), makePod('web-1')]);
  const mymind = makeApp('MyMind', [makePod('mm-0')]);

  function renderParty() {
    render(
      <ActionsContext.Provider value={noActions}>
        <PartyScreen snapshot={makeSnapshot([logiq, mymind])} now={new Date()} phone />
      </ActionsContext.Provider>,
    );
  }

  it('makes every character one link to its card, named with HP', () => {
    renderParty();
    const link = screen.getByRole('link', { name: 'LogiQ, 2 z 3 podów działa' });
    expect(link.getAttribute('href')).toBe('#/app/ns/LogiQ');
    expect(screen.getByRole('link', { name: 'MyMind, 1 z 1 poda działa' })).toBeTruthy();
  });

  it('counts trouble in the header and shows the worst effect', () => {
    renderParty();
    expect(screen.getByText('1 kłopot')).toBeTruthy();
    expect(screen.getByText('Nieprzytomny: CrashLoopBackOff')).toBeTruthy();
  });

  it('keeps the HP bar labelled', () => {
    renderParty();
    expect(screen.getAllByRole('img', { name: 'LogiQ, 2 z 3 podów działa' })).toHaveLength(1);
  });
});

describe('bottom bar', () => {
  it('marks the current screen and keeps 44 px targets as links', () => {
    render(<BottomNav current="map" />);
    const nav = screen.getByRole('navigation', { name: 'Menu główne' });
    const links = nav.querySelectorAll('a');
    expect([...links].map((a) => a.textContent)).toEqual(['Drużyna', 'Obóz', 'Mapa', 'Dziennik']);
    expect(screen.getByRole('link', { name: 'Mapa' }).getAttribute('aria-current')).toBe('page');
    expect(screen.getByRole('link', { name: 'Obóz' }).getAttribute('aria-current')).toBeNull();
  });
});

describe('message window quick actions', () => {
  it('offers buttons under the message', async () => {
    const revive = vi.fn();
    render(
      <MessageWindow
        text="api-0 w LogiQ padł."
        isResult={false}
        actions={[
          { label: 'Wskrześ', onClick: revive },
          { label: 'Dziennik', onClick: () => {}, disabled: true },
        ]}
      />,
    );
    await userEvent.setup().click(screen.getByRole('button', { name: 'Wskrześ' }));
    expect(revive).toHaveBeenCalledOnce();
    expect(screen.getByRole('button', { name: 'Dziennik' })).toHaveProperty('disabled', true);
    expect(screen.getByRole('status').textContent).toContain('api-0 w LogiQ padł.');
  });
});
