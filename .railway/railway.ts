import { defineRailway, image, preserve, project, service, volume, type ProjectResourceInput } from "railway/iac";

const rootPassword = process.env.PARCEL_RAILWAY_ROOT_PASSWORD;
const readerPassword = process.env.PARCEL_RAILWAY_API_PASSWORD;
const bootstrapMode = process.env.PARCEL_RAILWAY_BOOTSTRAP;
const setSecrets = process.env.PARCEL_RAILWAY_SET_SECRETS === "1";
const mongoHost = "${{mongo.RAILWAY_PRIVATE_DOMAIN}}";

export default defineRailway(() => {
  const data = volume("parcel-mongo-data", { sizeMB: 500, region: "iad" });
  const mongo = service("mongo", {
    source: image("mongo:8.0"),
    start: "docker-entrypoint.sh mongod --bind_ip_all --ipv6 --setParameter indexBuildMinAvailableDiskSpaceMB=100",
    deploy: { requiredMountPath: "/data/db", sleepApplication: true },
    env: {
      MONGO_INITDB_ROOT_USERNAME: "parcel_admin",
      MONGO_INITDB_ROOT_PASSWORD: setSecrets && rootPassword
        ? { value: rootPassword, isSealed: true }
        : preserve(),
    },
    volumeMounts: { "/data/db": data },
  });

  const api = service("api", {
    build: { builder: "DOCKERFILE", dockerfilePath: "Dockerfile" },
    deploy: {
      healthcheckPath: "/ready",
      healthcheckTimeout: 60,
      drainingSeconds: 10,
      sleepApplication: true,
    },
    env: {
      PORT: "8080",
      MONGO_URL: setSecrets && readerPassword
        ? { value: "mongodb://parcel_api:" + readerPassword + "@" + mongoHost + ":27017/parcel?authSource=parcel", isSealed: true }
        : preserve(),
    },
  });

  const resources: ProjectResourceInput[] = [data, mongo, api];
  if (bootstrapMode === "1" || bootstrapMode === "preserve") {
    const initializerPassword = process.env.PARCEL_RAILWAY_INIT_PASSWORD ?? "";
    const seedPassword = process.env.PARCEL_RAILWAY_SEED_PASSWORD ?? "";
    if (bootstrapMode === "1" && (!rootPassword || !readerPassword || !initializerPassword || !seedPassword)) {
      throw new Error("Supply all four Railway passwords for the one-off database setup.");
    }
    const sealed = (value: string) => bootstrapMode === "preserve" ? preserve() : { value, isSealed: true };
    const roleURL = (username: string, password: string) =>
      "mongodb://" + username + ":" + password + "@" + mongoHost + ":27017/parcel?authSource=parcel";

    resources.push(service("bootstrap", {
      build: { builder: "DOCKERFILE", dockerfilePath: "Dockerfile" },
      deploy: { startCommand: "/usr/local/bin/parcel bootstrap", restartPolicyType: "NEVER" },
      env: {
        MONGO_URL: sealed("mongodb://parcel_admin:" + rootPassword + "@" + mongoHost + ":27017/admin?authSource=admin"),
        MONGO_API_PASSWORD: sealed(readerPassword ?? ""),
        MONGO_INIT_PASSWORD: sealed(initializerPassword),
        MONGO_SEED_PASSWORD: sealed(seedPassword),
        MONGO_INIT_URL: sealed(roleURL("parcel_init", initializerPassword)),
        MONGO_SEED_URL: sealed(roleURL("parcel_seed", seedPassword)),
      },
    }));
  }

  return project("Pick & Parcel", { resources });
});
