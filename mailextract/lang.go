package mailextract

// Words in languages other than English and Vietnamese, joined to the lists in code.go and
// link.go. Only nouns that mean a code belong here, not the verb "to confirm": that also comes
// with every order.
const (
	// Any code.
	foreignCode = `|código|codigo|(?:su|tu) clave|clave (?:de acceso|dinámica|temporal|única)|contraseña temporal|senha (?:de uso único|temporária|de acesso)|codice|einmalpasswort|einmalkennwort` +
		`|код|кода|(?:одноразовый|временный|одноразовий) пароль|kod|kodu|kodunuz|kodun|kode|kód|kódja|kódod|codul|koodi|koodisi|κωδικός|κωδικό` +
		`|รหัส|رمز|كود|کد|קוד|कोड|ओटीपी|コード|코드` +
		foreignCompound

	// One word that already says which code.
	foreignCompound = `|(?:bestätigungs|sicherheits|verifizierungs|anmelde|zugangs|einmal|freischalt)code` +
		`|(?:verificatie|beveiligings|inlog|toegangs|bevestigings)code` +
		`|(?:verifierings|säkerhets|engångs|inloggnings|bekräftelse)kod(?:en)?|(?:bekræftelses|sikkerheds|sikkerhets|engangs|bekreftelses|verifiserings|verifikations)kode(?:n)?` +
		`|(?:vahvistus|turva|kertakäyttö)koodi(?:si)?` +
		`|验证码|驗證碼|校验码|校驗碼|动态码|動態碼|动态密码|動態密碼|一次性密码|一次性密碼|安全码|安全碼|确认码|確認碼|登录码|登入碼|激活码` +
		`|認証コード|認証番号|確認コード|確認番号|検証コード|ワンタイムパスワード|ワンタイムコード|セキュリティコード|セキュリティーコード|パスコード|ログインコード` +
		`|인증 ?번호|인증 ?코드|확인 ?코드|보안 ?코드|로그인 ?코드|일회용 ?비밀번호`

	// Says which code, next to a word above.
	foreignStrong = `|verificación|verificacion|verificação|verificacao|vérification|verifica|confirmación|confirmação|seguridad|segurança|sécurité|sicurezza|connexion|un solo uso|usage unique` +
		`|подтверждения|входа|проверки|безопасности|проверочный|одноразовый|підтвердження|одноразовий|weryfikacyjny|jednorazowy|bezpieczeństwa` +
		`|doğrulama|onay|güvenlik|tek kullanımlık|verifikasi|konfirmasi|otentikasi|keamanan|pengesahan` +
		`|ověřovací|jednorázový|overovací|ellenőrző|megerősítő|verificare|confirmare|επαλήθευσης|επιβεβαίωσης` +
		`|ยืนยัน|التحقق|تحقق|التأكيد|تایید|تأیید|האימות|אימות|सत्यापन` +
		foreignCompound

	foreignAction = `|usa|use|introduce|ingresa|digite|insira|saisissez|entrez|utilisez|inserisci|eingeben|verwenden|введите|используйте|wpisz|girin|masukkan|gunakan|输入|輸入|以下|次の|入力|입력|กรอก|أدخل`

	// Nouns whose number is not a code; the first ones hide the word "code" inside them.
	foreignOther = `|(?:código|codigo) (?:postal|de (?:pedido|descuento|desconto|producto|produto|barras|error|reserva|seguimiento|rastreio|promoción|área))|code (?:postal|promo|de réduction|de suivi|erreur)|codice (?:postale|prodotto|sconto|fiscale|ordine|cliente)|kode (?:pos|pembayaran|bayar|promo|voucher|pesanan|booking)|kod (?:odbioru|pocztowy|rabatowy)|posta kodu|takip kodu|ürün kodu|protocolo|indirim kodu|почтовый код|код (?:товара|заказа|города|ошибки|получения)` +
		`|pedido|commande|facture|factura|fatura|bestellung|bestellnummer|rechnung|rechnungsnummer|kundennummer|sendungsnummer|bestelling|factuur|ordine|fattura|заказ|заказа|замовлення|счет|счёт|zamówienie|zamówienia|faktura|sipariş|pesanan|objednávka|teléfono|téléphone|telefon|телефон` +
		`|订单|訂單|单号|單號|邮编|邮政编码|郵遞區號|优惠码|優惠碼|金额|尾号|电话|注文番号|注文|伝票番号|郵便番号|クーポンコード|商品コード|エラーコード|電話番号|お客様番号|주문 ?번호|주문|운송장 ?번호|전화 ?번호|우편 ?번호|쿠폰 ?코드|할인 ?코드|계좌 ?번호|상품 ?코드|고객 ?번호|คำสั่งซื้อ|รหัสไปรษณีย์|รหัสส่วนลด|الطلب|رمز الخصم|الرمز البريدي|הזמנה`

	foreignUnits = `|元|円|원|บาท|руб|zł|tl|分钟|分鐘|分|분|мин|minutos|minuten`

	// Labels and sentences of links.
	foreignReset = `|(?:restablecer|cambiar|recuperar|restablece) (?:tu |su |la )?(?:contraseña|clave)|(?:redefinir|recuperar|alterar|redefina) (?:sua |a )?senha|(?:réinitialiser|réinitialisez|changer|modifier) (?:le |votre |mon )?mot de passe|passwort (?:zurücksetzen|ändern|vergessen)|(?:reimposta|reimpostare|cambia) (?:la )?password|wachtwoord (?:resetten|herstellen|wijzigen|opnieuw instellen)` +
		`|(?:сбросить|восстановить|сменить|изменить|скинути|змінити) пароль|сброс пароля|(?:zresetuj|resetuj|ustaw nowe|zmień) hasło|şifre(?:ni|nizi|mi)? sıfırla|(?:şifreyi|parolayı) sıfırla|(?:atur ulang|ubah|reset) (?:kata sandi|password)|återställ (?:ditt )?lösenord|(?:nulstil|tilbakestill) (?:din |ditt )?(?:adgangskode|passord)|obnovit heslo` +
		`|(?:重置|重设|重設|修改|找回)密(?:码|碼)|パスワード(?:を|の)?(?:再設定|リセット|変更)|비밀번호(?:를)? ?(?:재설정|변경|초기화)|(?:รีเซ็ต|ตั้ง)รหัสผ่าน|إعادة تعيين كلمة المرور|איפוס (?:ה)?סיסמה`
	foreignLogin = `|(?:iniciar|inicia|inicie) sesión|acceder|ingresar|entrar|fazer login|se connecter|connectez-vous|connexion|anmelden|einloggen|accedi|inloggen|aanmelden|войти|увійти|zaloguj|giriş yap|oturum aç|masuk|logga in|log ind|logg inn|přihlásit|kirjaudu|bejelentkezés|σύνδεση` +
		`|登录|登錄|登入|ログイン|サインイン|로그인|เข้าสู่ระบบ|تسجيل الدخول|התחבר(?:ות)?|लॉग ?इन`
	foreignVerify = `|verificar|verifique|verifica|confirmar|confirme|confirma|activar|ativar|ative|vérifier|vérifiez|confirmer|confirmez|activer|activez|bestätigen|bestätige|verifizieren|aktivieren|freischalten|conferma|confermare|attiva|attivare|bevestigen|bevestig|verifiëren|verifieer|activeren|activeer` +
		`|подтвердить|подтвердите|активировать|активируйте|підтвердити|активувати|potwierdź|zweryfikuj|aktywuj|doğrula|onayla|etkinleştir|verifikasi|konfirmasi|aktifkan|aktivasi|bekräfta|verifiera|aktivera|bekræft|bekreft|aktiver|potvrdit|ověřit|aktivovat|vahvista|megerősítés|confirmă|επιβεβαίωση` +
		`|验证|驗證|激活|啟用|确认(?:邮箱|邮件|电子邮件|账号|账户)|確認(?:信箱|郵件|電子郵件|帳號)|認証|検証|有効化|本人確認|メールアドレス(?:を|の)?確認|인증|활성화|이메일 ?(?:주소 ?)?확인|ยืนยัน|เปิดใช้งาน|تأكيد|تحقق|تفعيل|אימות|אמת|सत्यापित`
	foreignInvite = `|aceptar (?:la )?invitación|aceitar (?:o )?convite|accepter l['’]invitation|einladung annehmen|accetta (?:l['’])?invito|uitnodiging accepteren|принять приглашение|przyjmij zaproszenie|daveti kabul et|terima undangan|接受邀请|接受邀請|招待を(?:承諾|受ける)|초대 ?수락`
	foreignBad    = `|contato|contacto|kontakt|oferta|ofertas|offre|angebot|penawaran|descuento|desconto|rabatt|gutschein|tilbud|tilbudet|asistencia|presença|teilnahme|(?:zum|für den|den|unseren) newsletter|pesan masuk|优惠|優惠|优惠券|クーポン|쿠폰|할인|cancelar|(?:darse|darme|dar) de baja|suscripción|annuler|(?:se )?désabonner|(?:se )?désinscrire|désinscription|abbestellen|(?:newsletter|benachrichtigungen) abmelden|stornieren|annulla|disiscriviti|annullare|annuleren|uitschrijven|afmelden|отписаться|отписка|отменить|відписатися|wypisz|anuluj|iptal|abonelikten|berhenti berlangganan|batalkan|avregistrera|afmeld|avslutt` +
		`|pedido|commande|bestellung|bestelling|ordine|заказ|замовлення|zamówienie|sipariş|pesanan|退订|退訂|取消|订单|訂單|配信停止|キャンセル|注文|수신 ?거부|취소|주문|ยกเลิก|คำสั่งซื้อ|إلغاء|الطلب|ביטול`
	foreignGeneric = `|continuar|siguiente|empezar|começar|continuer|commencer|suivant|weiter|fortfahren|jetzt starten|loslegen|continua|inizia|avanti|doorgaan|verder|продолжить|начать|далее|продовжити|kontynuuj|dalej|devam et|başla|lanjutkan|mulai|fortsätt|fortsæt|fortsett|pokračovat` +
		`|继续|繼續|点击这里|點擊這裡|开始|続ける|続行|こちら|次へ|계속|계속하기|시작하기|여기|ดำเนินการต่อ|คลิกที่นี่|متابعة|اضغط هنا|המשך|जारी रखें`
)
