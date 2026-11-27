import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/friend_map_pin.dart';
import '../components/gradient_overlays.dart';
import '../components/map_tile_layer.dart';
import '../components/svg_icon.dart';
import '../components/user_location_marker.dart';
import '../controller/nearby_friend_controller.dart';
import '../service/location_provider.dart';

/// マップ画面。自分の現在地と、近くにいるフレンドを地図に表示する。
class MapView extends StatefulWidget {
  const MapView({super.key});

  /// 現在地がまだ取得できていないときに表示する場所（大阪駅）。旧アプリのサンプルと同じ。
  static const LatLng fallbackCenter = LatLng(
    34.70262239561115,
    135.49598158093102,
  );

  @override
  State<MapView> createState() => _MapViewState();
}

class _MapViewState extends State<MapView> {
  final MapController _mapController = MapController();

  late final NearbyFriendController _nearbyController;

  /// 地図が自分の現在地を追いかけているか。地図を指で動かすと false になる。
  bool _isFollowing = true;

  /// 地図の準備ができたか。準備前に地図を動かすとエラーになるので、確認に使う。
  bool _isMapReady = false;

  @override
  void initState() {
    super.initState();
    _nearbyController = context.read<NearbyFriendController>();
    _nearbyController.userLocation.addListener(_onLocationChanged);
  }

  @override
  void dispose() {
    _nearbyController.userLocation.removeListener(_onLocationChanged);
    _mapController.dispose();
    super.dispose();
  }

  /// 現在地が更新されたとき、追いかけているなら地図の中心を動かす。
  void _onLocationChanged() {
    final location = _nearbyController.userLocation.value;
    if (_isFollowing && _isMapReady && location != null) {
      _mapController.move(
        LatLng(location.latitude, location.longitude),
        _mapController.camera.zoom,
      );
    }
  }

  /// 現在地ボタン。現在地へ戻って、追いかけるようにする。
  void _followUser() {
    final location = _nearbyController.userLocation.value;
    setState(() => _isFollowing = true);
    if (location != null && _isMapReady) {
      _mapController.move(
        LatLng(location.latitude, location.longitude),
        _mapController.camera.zoom,
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final initialLocation = _nearbyController.userLocation.value;
    final initialCenter = initialLocation == null
        ? MapView.fallbackCenter
        : LatLng(initialLocation.latitude, initialLocation.longitude);

    return Stack(
      children: [
        FlutterMap(
          mapController: _mapController,
          options: MapOptions(
            initialCenter: initialCenter,
            initialZoom: 16,
            onMapReady: () {
              _isMapReady = true;
              _onLocationChanged();
            },
            // 利用者が地図を動かしたら、現在地の追いかけをやめる。
            onPositionChanged: (camera, hasGesture) {
              if (hasGesture && _isFollowing) {
                setState(() => _isFollowing = false);
              }
            },
          ),
          children: [
            const MapTileLayer(),
            ListenableBuilder(
              listenable: Listenable.merge([
                _nearbyController,
                _nearbyController.userLocation,
                _nearbyController.heading,
              ]),
              builder: (context, child) =>
                  MarkerLayer(markers: _buildMarkers()),
            ),
          ],
        ),
        const GradientOverlays(),
        Positioned(
          right: 30,
          bottom: 150,
          child: GestureDetector(
            key: const Key('location_button'),
            onTap: _followUser,
            child: SvgIcon(_isFollowing ? 'location_fill' : 'location'),
          ),
        ),
      ],
    );
  }

  /// 自分（向いている方向を指す矢印）と、近くにいるフレンドのピン。フレンドのピンは先端がその場所を指す。
  List<Marker> _buildMarkers() {
    final GeoPoint? userLocation = _nearbyController.userLocation.value;
    return [
      for (final friend in _nearbyController.friends)
        Marker(
          point: LatLng(friend.latitude, friend.longitude),
          width: FriendMapPin.size,
          height: FriendMapPin.size,
          alignment: Alignment.topCenter,
          child: FriendMapPin(name: friend.username, icon: friend.icon),
        ),
      if (userLocation != null)
        Marker(
          point: LatLng(userLocation.latitude, userLocation.longitude),
          width: UserLocationMarker.size,
          height: UserLocationMarker.size,
          // 矢印は丸の中心が現在地。向いている方向へ回す。
          child: UserLocationMarker(heading: _nearbyController.heading.value),
        ),
    ];
  }
}
