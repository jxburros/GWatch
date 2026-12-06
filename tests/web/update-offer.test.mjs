// A build run from source reports version "dev", which the service counts as
// older than every release. The first thing such a build showed was an offer to
// replace itself with the latest release (#217). The header badge and the
// prompt on opening now leave a development build alone.

import './dom.mjs';
import test from 'node:test';
import assert from 'node:assert/strict';
import { updateWorthOffering } from '../../web/api.js';

test('an update is offered for a release build, and not for a development build', () => {
  assert.equal(updateWorthOffering({ updateAvailable: true, currentIsDev: false }), true);
  assert.equal(updateWorthOffering({ updateAvailable: true, currentIsDev: true }), false, 'a development build is left alone');
  assert.equal(updateWorthOffering({ updateAvailable: false, currentIsDev: false }), false);
  assert.equal(updateWorthOffering({ updateAvailable: true, error: 'offline' }), false, 'a failed check offers nothing');
  assert.equal(updateWorthOffering(null), false);
  assert.equal(updateWorthOffering(undefined), false);
});
