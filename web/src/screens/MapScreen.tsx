import { ScreenHead } from '../components/ScreenHead';
import { ui } from '../text/pl';

/** Mapa: addresses from Ingress and HTTPRoute, with TLS. Filled in milestone 5. */
export function MapScreen() {
  return <ScreenHead title={ui.screens.map} />;
}
