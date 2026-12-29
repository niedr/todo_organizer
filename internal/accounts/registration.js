const registration=el('registration');
const registerForm=registration.querySelector('form');
const registerStatus=registerForm.querySelector('[role=status]');
registration.querySelector('header button').onclick=()=>registration.close();
registration.addEventListener('close',()=>{
  registerForm.reset();
  registerStatus.textContent='';
});

el('open-registration').onclick=()=>{
  if(loginBusy || logoutBusy) return;
  message.textContent='';
  el('registration-success').textContent='';
  const login=el('login').elements;
  login.password.value='';
  registerForm.elements.email.value=login.email.value;
  registration.showModal();
};
registerForm.onsubmit=async e=>{
  e.preventDefault();
  const form=e.target, fields=form.elements;
  const button=form.querySelector('button');
  if(button.disabled || !registration.open) return;
  if(fields.password.value!==fields.repeat.value) {
    registerStatus.textContent='Die Passwörter stimmen nicht überein.';
    fields.repeat.focus();
    return;
  }
  const password=fields.password.value;
  if(/[\p{Extended_Pictographic}\p{Regional_Indicator}\p{Emoji_Modifier}\u20E3]/u.test(password)) {
    registerStatus.textContent='Bitte verwende keine Emojis im Passwort.';
    fields.password.focus();
    return;
  }
  if(Intl.Segmenter && Array.from(new Intl.Segmenter('de').segment(password)).length<6) {
    registerStatus.textContent='Das Passwort muss mindestens 6 Zeichen lang sein.';
    fields.password.focus();
    return;
  }
  const generation=++epoch;
  button.disabled=el('open-registration').disabled=true;
  for(const field of form.querySelectorAll('input')) field.readOnly=true;
  registerStatus.textContent='Konto wird erstellt …';
  const email=fields.email.value.trim();
  try {
    await api('/api/v1/register','POST',{email,password});
    if(generation!==epoch || !registration.open) return;
    registration.close();
    el('login').elements.email.value=email;
    el('login').elements.password.focus();
    el('registration-success').textContent='Konto erstellt. Du kannst dich jetzt anmelden.';
  } catch(error) {
    if(generation!==epoch || !registration.open) return;
    registerStatus.textContent=error.status===403?'Der Betreiber muss die App zuerst einrichten.':
      error.status===409?'Diese E-Mail-Adresse ist bereits vergeben.':
      error.code==='password too short'?'Das Passwort muss mindestens 6 Zeichen lang sein.':
      error.code==='password too long'?'Das Passwort ist zu lang. Bitte kürze es.':
      error.code==='emoji not supported'?'Bitte verwende keine Emojis im Passwort.':
      error.status===400?'Prüfe die E-Mail-Adresse und dein Passwort.':
      'Ergebnis unklar. Versuche zuerst, dich anzumelden.';
  } finally {
    button.disabled=el('open-registration').disabled=false;
    for(const field of form.querySelectorAll('input')) field.readOnly=false;
  }
};
