# launchs 用の gateway イメージ。
# docker-compose.prod.yml では設定ファイルをマウントするが、launchs は公開イメージだけを動かすので、設定をイメージに入れる。
# 接続先の api / auth は、起動時の環境変数 API_UPSTREAM / AUTH_UPSTREAM (例: host:8080) で渡す。
# nginx 公式イメージは、/etc/nginx/templates/*.template の ${変数} を、起動時に環境変数で置き換えて conf.d に出力する。
FROM nginx:1.27-alpine

# 200 以外のアクセスログの出力先
RUN mkdir -p /var/logs/errors

COPY proxy_params /etc/nginx/proxy_params
COPY launchs/default.conf.template /etc/nginx/templates/default.conf.template
