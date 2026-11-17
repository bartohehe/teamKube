// @vitest-environment jsdom
import { cleanup, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Bar } from './Bar';
import { ConfirmDialog } from './ConfirmDialog';

afterEach(cleanup);

/** A page with the button that opens the dialog, like the card. */
function Harness({ onConfirm = () => {} }: { onConfirm?: () => void }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <button type="button" onClick={() => setOpen(true)}>
        Odpraw z drużyny
      </button>
      {open && (
        <ConfirmDialog
          title="Odprawić LogiQ z drużyny?"
          text="Usuwa 2 zasoby (logiq-api, logiq-web) i wszystkie ich pody."
          requireText="logiq"
          requireLabel={['Wpisz', ', żeby potwierdzić']}
          confirmLabel="Odpraw"
          cancelLabel="Zostaw w drużynie"
          onConfirm={onConfirm}
          onCancel={() => setOpen(false)}
        />
      )}
    </>
  );
}

async function openDialog(onConfirm?: () => void) {
  const user = userEvent.setup();
  render(<Harness onConfirm={onConfirm} />);
  const opener = screen.getByRole('button', { name: 'Odpraw z drużyny' });
  await user.click(opener);
  return { user, opener };
}

describe('ConfirmDialog', () => {
  it('is an alert dialog named by its title, with focus on the text field', async () => {
    await openDialog();
    const dialog = screen.getByRole('alertdialog', { name: 'Odprawić LogiQ z drużyny?' });
    expect(dialog).toHaveProperty('ariaModal', 'true');
    expect(document.activeElement).toBe(screen.getByRole('textbox'));
  });

  it('enables the destructive command only after the namespace is typed', async () => {
    const onConfirm = vi.fn();
    const { user } = await openDialog(onConfirm);
    const confirm = screen.getByRole('button', { name: 'Odpraw' });

    await user.type(screen.getByRole('textbox'), 'logi');
    expect(confirm).toHaveProperty('disabled', true);
    await user.type(screen.getByRole('textbox'), 'q');
    expect(confirm).toHaveProperty('disabled', false);

    await user.click(confirm);
    expect(onConfirm).toHaveBeenCalledOnce();
  });

  it('closes on Esc and gives focus back to the opener', async () => {
    const { user, opener } = await openDialog();
    await user.keyboard('{Escape}');
    expect(screen.queryByRole('alertdialog')).toBeNull();
    expect(document.activeElement).toBe(opener);
  });

  it('keeps Tab inside the dialog', async () => {
    const { user } = await openDialog();
    const field = screen.getByRole('textbox');
    const keep = screen.getByRole('button', { name: 'Zostaw w drużynie' });

    // The confirm command is disabled, so the cycle is field -> keep -> field.
    await user.tab();
    expect(document.activeElement).toBe(keep);
    await user.tab();
    expect(document.activeElement).toBe(field);
    await user.tab({ shift: true });
    expect(document.activeElement).toBe(keep);
  });
});

describe('Bar', () => {
  it('is an image with the numbers in its label', () => {
    render(<Bar percent={33} tone="hp-low" label="HP: 1 z 3 podów działa" />);
    expect(screen.getByRole('img', { name: 'HP: 1 z 3 podów działa' })).toBeTruthy();
  });
});
