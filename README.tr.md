# ai-captcha-solver

[English](README.md)

Görsel CAPTCHA'lardaki metni, görsel okuyabilen yapay zeka modelleriyle çözen bir Go kütüphanesi. Gemini, OpenAI ve Anthropic API'lerini ve bunlarla uyumlu sunucuları destekler. Yalnızca Go standart kütüphanesini kullanır.

## Kurulum

```bash
go get github.com/KilimcininKorOglu/ai-captcha-solver
```

Go 1.26.12 veya üstü gerekir. Paketin adı `captcha`.

## Hızlı Başlangıç

```go
package main

import (
	"fmt"
	"log"
	"os"

	captcha "github.com/KilimcininKorOglu/ai-captcha-solver"
)

func main() {
	image, err := os.ReadFile("captcha.jpg")
	if err != nil {
		log.Fatal(err)
	}

	cfg := captcha.Config{APIKey: os.Getenv("GEMINI_API_KEY")}
	if err := captcha.Validate(cfg); err != nil {
		log.Fatal(err)
	}

	code, err := captcha.New(cfg).Solve(image)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(code)
}
```

`Solve`, kodu küçük harf ve rakam olarak döndürür. JPEG görsel kullanın, çünkü kütüphane her görseli `image/jpeg` olarak gönderir.

Bir solver oluşturun ve onu tekrar kullanın. Aynı solver'ı birden fazla goroutine aynı anda güvenle kullanabilir.

## Provider'lar

| Provider    | Varsayılan base URL                                | Varsayılan model        | Key pool | API key alma adresi                                         |
|-------------|----------------------------------------------------|-------------------------|----------|-------------------------------------------------------------|
| `gemini`    | `https://generativelanguage.googleapis.com/v1beta` | `gemini-2.5-flash-lite` | Var      | [Google AI Studio](https://aistudio.google.com/app/apikey)  |
| `openai`    | `https://api.openai.com`                           | Yok, zorunlu            | Yok      | [OpenAI Platform](https://platform.openai.com/api-keys)     |
| `anthropic` | `https://api.anthropic.com`                        | Yok, zorunlu            | Yok      | [Claude Console](https://platform.claude.com/settings/keys) |

Seçtiğiniz model görsel girdi kabul etmelidir.

### OpenAI

```go
solver := captcha.New(captcha.Config{
	Provider: "openai",
	APIKey:   os.Getenv("OPENAI_API_KEY"),
	Model:    "gpt-6-luna",
})
```

İlk istek `max_tokens` ve `temperature: 0` alanlarını kullanır. Model bu alanları reddederse solver isteği `max_completion_tokens` ile ve `temperature` olmadan yeniden gönderir. Sonraki isteklerde de bu biçimi kullanır.

### Anthropic

```go
solver := captcha.New(captcha.Config{
	Provider: "anthropic",
	APIKey:   os.Getenv("ANTHROPIC_API_KEY"),
	Model:    "claude-haiku-5-5",
})
```

### Uyumlu Sunucular ve Proxy'ler

Aynı API'yi sunan başka bir sunucu için `BaseURL` alanını ayarlayın:

```go
solver := captcha.New(captcha.Config{
	Provider: "openai",
	BaseURL:  "https://my-proxy.example.com",
	APIKey:   os.Getenv("API_KEY"),
	Model:    "model-id",
})
```

| Provider    | `BaseURL` sonuna eklenen yol      |
|-------------|-----------------------------------|
| `gemini`    | `/models/<model>:generateContent` |
| `openai`    | `/v1/chat/completions`            |
| `anthropic` | `/v1/messages`                    |

Gemini için `BaseURL` sürümü içermelidir, örneğin `/v1beta`. OpenAI ve Anthropic için tam yolla biten bir `BaseURL` olduğu gibi kullanılır.

### NVIDIA NIM Modelleri (HermesTech)

[HermesTech](https://nvidia.hermestech.uk), NVIDIA NIM modellerini Anthropic Messages API üzerinden sunar. Erişim key'i almak için sayfada e-posta adresinizle kaydolun.

```go
solver := captcha.New(captcha.Config{
	Provider: "anthropic",
	BaseURL:  "https://nvidia.hermestech.uk",
	APIKey:   os.Getenv("HERMESTECH_API_KEY"),
	Model:    "gorsel-model-id",
})
```

[Model listesi](https://nvidia.hermestech.uk/v1/models), sunucunun şu anda sunduğu modelleri gösterir. Görsel kabul eden bir model seçin.

## Yapılandırma

| Alan         | Tip        | Varsayılan              | Açıklama                                                      |
|--------------|------------|-------------------------|---------------------------------------------------------------|
| `Provider`   | `string`   | `gemini`                | `gemini`, `openai` veya `anthropic`                           |
| `BaseURL`    | `string`   | Provider varsayılanı    | Uyumlu sunucunun veya proxy'nin adresi                        |
| `APIKey`     | `string`   |                         | Tek API key                                                   |
| `APIKeys`    | `[]string` |                         | Key pool, yalnızca Gemini. `APIKey` alanına göre önceliklidir |
| `Model`      | `string`   | `gemini-2.5-flash-lite` | Model ID. OpenAI ve Anthropic için zorunludur                 |
| `Prompt`     | `string`   | Hazır CAPTCHA prompt'u  | Görselle birlikte gönderilen talimat                          |
| `MaxRetries` | `int`      | `5`                     | En fazla deneme sayısı. Rate limit deneme sayılmaz            |

`captcha.Validate(cfg)` şu durumlarda hata döndürür:

- API key yoksa.
- Gemini dışındaki bir provider için `APIKeys` ayarlandıysa.
- OpenAI veya Anthropic için `Model` boşsa.

Bu fonksiyonu `New` fonksiyonundan önce çağırın. `New`, provider bilinmiyorsa veya zorunlu model eksikse panic verir.

## Key Pool (Yalnızca Gemini)

```go
solver := captcha.New(captcha.Config{
	APIKeys: []string{
		os.Getenv("GEMINI_KEY_1"),
		os.Getenv("GEMINI_KEY_2"),
	},
})
```

Solver key'leri sırayla kullanır ve beklemedeki key'i atlar. Google [rate limit](https://aistudio.google.com/docs/rate-limits) değerlerini API key başına değil, proje başına uygular. Bu yüzden farklı projelerin key'lerini kullanın. Eylül 2026'da `gemini-2.5-flash-lite` modelinin ücretsiz kullanım sınırı proje başına günde 20 istekti.

## Hatalar ve Yeniden Denemeler

| Olay                                         | Gemini                                                                                      | OpenAI ve Anthropic                               |
|----------------------------------------------|---------------------------------------------------------------------------------------------|---------------------------------------------------|
| HTTP 429, günlük kota                        | Key, Pasifik saatiyle gece yarısına kadar beklemeye alınır. `Solve` sıradaki key'i kullanır | Diğer HTTP 429 yanıtlarıyla aynıdır               |
| Diğer HTTP 429 yanıtları                     | Key, API'nin verdiği süre kadar beklemeye alınır. `Solve` sıradaki key'i kullanır           | `Solve` bekler ve yeniden dener                   |
| HTTP 401 veya 403                            | Key 24 saat beklemeye alınır. `Solve` sıradaki key'i kullanır                               | `Solve` hemen `AuthError` döndürür                |
| Diğer HTTP hataları, ağ hatası, geçersiz kod | Deneme sayılır, en fazla `MaxRetries` kez denenir                                           | Deneme sayılır, en fazla `MaxRetries` kez denenir |

- Tüm Gemini key'leri beklemedeyse `Solve`, ilk uygun olacak key'i bekler. Tek key kullanırken de aynı kural geçerlidir.
- Bekleme süresi `RetryInfo` detayından (Gemini) veya `Retry-After` header'ından gelir ve en fazla 60 saniyedir. İkisi de yoksa süre 60 saniyedir.
- Günlük sıfırlama sabit UTC-8 farkıyla hesaplanır. Böylece saat dilimi verisi olmayan sistemlerde de çalışır. Yaz saatinde key gerekenden bir saat fazla bekler.
- `Solve`, 5 dakikadan sonra yeni deneme başlatmaz. Bekleme bu sınırı aşacaksa hemen hata döndürür. Tek bir istek en fazla 30 saniye sürebilir.

## Nasıl Çalışır

1. Kütüphane görseli ve prompt'u modele gönderir.
2. Cevabı küçük harfe çevirir, harf ve rakam dışındaki her şeyi siler.
3. 4 ile 8 karakter arasındaki sonucu kabul eder. Model daha uzun bir metin yazarsa kodu tırnak içinde ve tek tek kelimelerde arar.
4. Model görseli okuyamadığını İngilizce olarak yazarsa bu cevap başarısız deneme sayılır.

Kütüphane yanlış kodu doğru koddan ayıramaz. Büyük ve küçük harf farkı da kaybolur, bu yüzden bu farkı arayan CAPTCHA'lara uygun değildir.

## Geliştirme

```bash
make test        # testleri çalıştırır
make test-race   # testleri race detector ile çalıştırır
make lint        # golangci-lint gerektirir
make fmt         # kodu biçimlendirir
```

Testler yerel mock sunucular kullanır, API key gerektirmez.

## Lisans

[MIT](LICENSE)
