// Hero: open and close the vault wall.
const wall = document.querySelector('.wall');
const lock = document.querySelector('.lock');
lock.addEventListener('click', () => {
  const locked = wall.toggleAttribute('data-locked');
  lock.querySelector('span').textContent = locked ? 'Unlock' : 'Lock';
});

// Password generator: same character sets, default length and sampling as
// internal/vault/password.go. Values stay in the page.
const sets = {
  lowercase: 'abcdefghijklmnopqrstuvwxyz',
  uppercase: 'ABCDEFGHIJKLMNOPQRSTUVWXYZ',
  digits: '0123456789',
  symbols: '!#$%&()*+,-./:;<=>?@[]^_{|}~'
};
const form = document.querySelector('#generator');
const field = form.querySelector('.password');
const copied = form.querySelector('[role="status"]');

function randomIndex(size) {
  const limit = 256 - 256 % size;
  const byte = new Uint8Array(1);
  do crypto.getRandomValues(byte); while (byte[0] >= limit);
  return byte[0] % size;
}

function generate() {
  const chosen = Object.keys(sets).filter(name => form.elements[name].checked).map(name => sets[name]);
  const length = Number(form.elements.size.value);
  form.querySelector('output').textContent = length;
  copied.textContent = chosen.length ? '' : 'Select at least one character type.';
  for (const button of form.querySelectorAll('button')) button.disabled = !chosen.length;
  field.textContent = '';
  if (!chosen.length) return;
  const alphabet = chosen.join('');
  let password;
  do {
    password = Array.from({ length }, () => alphabet[randomIndex(alphabet.length)]).join('');
  } while (!chosen.every(set => [...set].some(char => password.includes(char))));
  field.textContent = password;
}

form.addEventListener('input', generate);
form.addEventListener('submit', event => {
  event.preventDefault();
  generate();
});
form.querySelector('.copy').addEventListener('click', async () => {
  try {
    await navigator.clipboard.writeText(field.textContent);
    copied.textContent = 'Copied.';
  } catch {
    getSelection().selectAllChildren(field);
    copied.textContent = 'Copying is blocked here. The password is selected.';
  }
});
generate();
lock.hidden = form.hidden = false;
