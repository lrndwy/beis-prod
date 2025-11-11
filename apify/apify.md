# Jenis-Jenis Postingan di Media Sosial Imigrasi Soekarno-Hatta

## Facebook:
* Teks saja
* Teks + 1 foto
* Teks + album foto (banyak foto)
* Teks + video
* Teks + link

## Twitter (X):
* Teks saja
* Teks + foto tunggal
* Teks + beberapa foto
* Teks + video pendek

## Instagram:
* Foto tunggal (feed)
* Carousel (beberapa foto)
* Video feed / reels

## TikTok:
* Video pendek (konten utama)
* Beberapa foto

# Bentuk yang di inginkan:
json:
```json
{
   "data": [
      {
         "post_url": "http://social-media.com/xxxx",
         "caption": "xxxxxxx",
         "images": [
            "https://xxx.xxx",
            "https://xxx.xxx",
            "https://xxx.xxx",
            "https://xxx.xxx"
         ],
         "videoUrl": "",
      },
      {
         "post_url": "http://social-media.com/xxxx",
         "caption": "xxxxxxx",
         "images": [],
         "videoUrl": "https://social-media.com",
      },
   ]
}
```
