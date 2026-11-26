-- auth サービス専用の DB。
-- backend と DB を分けておくことで、auth を後から別の場所へ移しやすくする。
-- このスクリプトは DB ボリュームが空の初回起動時にだけ実行される。
CREATE DATABASE meecha_auth;
