package physics

import (
	"uuid"

	"github.com/go-gl/mathgl/mgl32"
)

//go:generate go run github.com/trogonengine/core/tools/schemagen

// Collider shapes.
const (
	ShapeBox     uint8 = iota // HalfExtents
	ShapeSphere               // Radius
	ShapeCapsule              // Radius, Height: a segment along local Y
	// ShapeMesh is the triangles of the mesh asset Mesh, scaled per axis
	// and double-sided. It may be static or kinematic. A mesh trigger
	// reports what touches its triangles: it is a surface with no inside.
	ShapeMesh
)

// Collider motions.
const (
	// MotionStatic is level geometry. It may move, but the broadphase is
	// rebuilt when it does.
	MotionStatic uint8 = iota
	// MotionKinematic is moved by gameplay every tick: doors, platforms.
	// It pushes and carries rigid bodies by how far it moved since the last
	// tick; a move of more than 2 m in one tick is a teleport and does not.
	MotionKinematic
)

// Collider is a shape at the entity's world.global_transform. Scale
// scales it: a box and a mesh per axis, a sphere and a capsule by the
// largest axis. An entity with a [RigidBody] too is dynamic, whatever its
// Motion.
//
//god3:component name=physics.collider id=10 version=1
type Collider struct {
	Shape uint8 `god3:"id=1,name=shape,class=authored,max=3,enum=box|sphere|capsule|mesh"`
	// Center offsets the shape in the entity's local space.
	Center      mgl32.Vec3 `god3:"id=2,name=center,class=authored,unit=m"`
	HalfExtents mgl32.Vec3 `god3:"id=3,name=half_extents,class=authored,min=0,unit=m"`
	Radius      float32    `god3:"id=4,name=radius,class=authored,min=0,unit=m"`
	// Height is the length of a capsule's segment, between the centres of
	// its end spheres.
	Height float32 `god3:"id=5,name=height,class=authored,min=0,unit=m"`
	Motion uint8   `god3:"id=6,name=motion,class=authored,max=1,enum=static|kinematic"`
	// Trigger makes the collider report overlaps instead of blocking.
	Trigger bool `god3:"id=7,name=trigger,class=authored"`
	// Layer is the layers the collider is on; queries and characters whose
	// mask shares a bit with it see it.
	Layer uint32 `god3:"id=8,name=layer,class=authored,flags=@layers"`
	// Mask is, for a trigger, the layers of characters, kinematic colliders
	// and rigid bodies it reports; for a rigid body, the layers that block
	// it. Two rigid bodies collide when each is on the other's mask.
	Mask uint32 `god3:"id=9,name=mask,class=authored,flags=@layers"`
	// Mesh is the GUID of the mesh asset of a ShapeMesh collider: usually
	// the one its gfx.mesh_instance draws, or a simpler collision mesh.
	Mesh uuid.UUID `god3:"id=10,name=mesh,class=authored,ref=asset:mesh"`
}

// DefaultCollider is a new Collider: a static 1 m box on layer 1.
func DefaultCollider() Collider {
	return Collider{Shape: ShapeBox, HalfExtents: mgl32.Vec3{0.5, 0.5, 0.5}, Radius: 0.5, Height: 1, Layer: 1, Mask: AllLayers}
}

// CharacterBody is a capsule moved by the character controller. The
// entity's origin is at the feet: the capsule's segment runs from Radius
// to Radius+Height above it. The velocity and capsule are in world units.
// Under a parent, displacement is converted to local space before writing
// world.transform. A singular parent freezes motion.
//
// Each physics step moves the body by Velocity times the tick's duration,
// sliding along what blocks it, stepping up ledges up to StepHeight, and
// snapping down to a floor within SnapLength while it walks on one. It
// then writes back Velocity without the part that went into a surface,
// and sets OnFloor and FloorNormal. Gameplay adds gravity and input to
// Velocity; physics never does.
//
//god3:component name=physics.character id=11 version=1
type CharacterBody struct {
	Radius     float32 `god3:"id=1,name=radius,class=authored,min=0.01,unit=m"`
	Height     float32 `god3:"id=2,name=height,class=authored,min=0,unit=m"`
	StepHeight float32 `god3:"id=3,name=step_height,class=authored,min=0,unit=m"`
	// MaxSlope is the steepest floor, from horizontal. Steeper surfaces
	// are walls: the body slides along them and does not climb.
	MaxSlope   float32 `god3:"id=4,name=max_slope,class=authored,min=0,max=1.57,unit=rad"`
	SnapLength float32 `god3:"id=5,name=snap_length,class=authored,min=0,unit=m"`
	// Layer is the layers the body is on (for triggers, queries and other
	// characters); Mask is the layers that block it.
	Layer uint32 `god3:"id=6,name=layer,class=authored,flags=@layers"`
	Mask  uint32 `god3:"id=7,name=mask,class=authored,flags=@layers"`

	Velocity    mgl32.Vec3 `god3:"id=8,name=velocity,class=runtime,unit=m/s"`
	OnFloor     bool       `god3:"id=9,name=on_floor,class=runtime"`
	FloorNormal mgl32.Vec3 `god3:"id=10,name=floor_normal,class=runtime"`
}

// DefaultCharacterBody is a new CharacterBody: a 1.8 m tall, 0.6 m wide
// capsule that climbs 0.35 m steps and 45 degree slopes.
func DefaultCharacterBody() CharacterBody {
	return CharacterBody{Radius: 0.3, Height: 1.2, StepHeight: 0.35, MaxSlope: 0.7853982, SnapLength: 0.2,
		Layer: 1, Mask: AllLayers}
}

// Axes of [RigidBody].LockRotation.
const (
	LockX uint8 = 1 << iota
	LockY
	LockZ
)

// RigidBody makes its entity's [Collider] a dynamic body: the physics step
// moves it by gravity, contacts and its velocity, and writes the entity's
// position and rotation. The collider is a box, a sphere or a capsule of
// uniform density, so its centre is the centre of mass. A mesh collider, a
// trigger, a character and a value out of range are refused; see
// [Space].Refused.
//
// Against a static or kinematic collider or a character the body's own
// Friction and Restitution count (a character has no friction). Between two
// bodies friction is the geometric mean of theirs and restitution the
// larger.
//
// Under a parent, motion is converted to local space before writing
// world.transform, as for a [CharacterBody]: the body rides a parent that
// gameplay moves, but not one that is itself a rigid body. A singular
// parent freezes it.
//
// The velocities and Sleeping are runtime state in world space: gameplay
// may set them before the step.
//
//god3:component name=physics.body id=13 version=1
type RigidBody struct {
	Mass float32 `god3:"id=1,name=mass,class=authored,min=0.001,unit=kg"`
	// Friction is the Coulomb coefficient: the body holds on a slope up to
	// atan(Friction).
	Friction float32 `god3:"id=2,name=friction,class=authored,min=0"`
	// Restitution is the share of an impact's speed the body bounces back
	// with. Impacts below 1 m/s do not bounce.
	Restitution    float32 `god3:"id=3,name=restitution,class=authored,min=0,max=1"`
	LinearDamping  float32 `god3:"id=4,name=linear_damping,class=authored,min=0,unit=1/s"`
	AngularDamping float32 `god3:"id=5,name=angular_damping,class=authored,min=0,unit=1/s"`
	// GravityScale multiplies the world's gravity; see [Space].Gravity.
	GravityScale float32 `god3:"id=6,name=gravity_scale,class=authored"`
	// LockRotation stops rotation about the body's own axes.
	LockRotation uint8 `god3:"id=7,name=lock_rotation,class=authored,flags=x|y|z"`
	// CanSleep lets the body stop being simulated once it and everything
	// it touches have been still for half a second.
	CanSleep bool `god3:"id=8,name=can_sleep,class=authored"`

	LinearVelocity  mgl32.Vec3 `god3:"id=9,name=linear_velocity,class=runtime,unit=m/s"`
	AngularVelocity mgl32.Vec3 `god3:"id=10,name=angular_velocity,class=runtime,unit=rad/s"`
	Sleeping        bool       `god3:"id=11,name=sleeping,class=runtime"`
}

// DefaultRigidBody is a new RigidBody: 1 kg, moderate friction, no bounce.
func DefaultRigidBody() RigidBody {
	return RigidBody{Mass: 1, Friction: 0.5, AngularDamping: 0.05, GravityScale: 1, CanSleep: true}
}
